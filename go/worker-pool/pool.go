package workerpool

import (
	"context"
	"errors"
	"sync"
)

// Job executes a unit of work (DB query, API call, etc.) and returns its result or an error.
// Hindi: Job ek function type hai jo ek kaam (DB query, API call, etc.) karta hai.
type Job[T any] func(ctx context.Context) (T, error)

// ErrInvalidWorkers is returned when workers <= 0.
// Hindi: Agar workers 0 ya negative ho to yeh error return hota hai.
var ErrInvalidWorkers = errors.New("workers must be greater than zero")

// Run executes jobs using at most workers concurrent goroutines and returns
// results in the same order as jobs.
// Hindi: Zyada se zyada workers goroutines chala ke jobs execute karta hai aur results same order me return karta hai.
func Run[T any](ctx context.Context, workers int, jobs []Job[T]) ([]T, error) {
	// Guard 1: fail fast if worker count is invalid (no context or goroutines created).
	// Hindi: Pehle hi check karo ki workers valid hai ya nahi (faltu allocation mat karo).
	if workers <= 0 {
		return nil, ErrInvalidWorkers
	}

	// Guard 2: nothing to run, return empty slice immediately.
	// Hindi: Agar jobs khaali hain to seedha empty slice return kar do.
	if len(jobs) == 0 {
		return []T{}, nil
	}

	// Derive a child cancellable context (like a kitchen stop alarm).
	// A failing job stops sibling workers without canceling the caller's parent ctx.
	// Parent cancellation still propagates down. defer cancel() prevents context leaks.
	// Hindi: Child context banao (kitchen stop alarm). defer cancel() exit pe clean up karta hai.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Cap workers to len(jobs) so we don't spawn idle goroutines (no idle chefs).
	// Hindi: Jobs se zyada workers start mat karo.
	if workers > len(jobs) {
		workers = len(jobs)
	}

	// Pre-allocated slice (NOT a channel) = numbered serving trays (#0, #1, ...).
	// Each job owns a unique index, so concurrent writes to results[idx] are race-free
	// without a mutex as long as wg.Wait() finishes before reading or returning results.
	// Hindi: Numbered trays wala fixed slice (channel nahi). Har worker apna alag index likhta hai — no mutex needed.
	results := make([]T, len(jobs))

	// Kept local to Run (NEVER package-level) so every call gets fresh state.
	// Hindi: Run ke andar rakha hai taaki har call ko apni fresh copy mile.
	var (
		errorOnce sync.Once
		firstErr  error
	)

	// Closure that captures errorOnce, firstErr, and cancel. Only the first
	// failing worker saves its error and rings the stop alarm (cancel) once.
	// Hindi: Sirf pehla failing worker error save karega aur ek hi baar cancel() call karega.
	recordErr := func(err error) {
		errorOnce.Do(func() {
			firstErr = err
			cancel()
		})
	}

	// Unbuffered channel of job indices (manager hands one ticket to a free chef).
	// Sending just the index gives a worker both jobs[idx] and results[idx].
	// Unbuffered = backpressure: dispatcher pauses until a worker is free.
	// Hindi: Unbuffered channel jo ek-ek karke job index free worker ko deta hai (automatic backpressure).
	idxCh := make(chan int)

	// Counts how many started workers are still running.
	// Hindi: Ginta hai ki kitne workers abhi chal rahe hain.
	var wg sync.WaitGroup

	// One worker = one chef pulling tickets from idxCh until it closes.
	// Channels are point-to-point (NOT broadcast), so each index goes to ONLY ONE worker.
	// Hindi: Ek worker = ek chef. Channel broadcast nahi karta, isliye ek job sirf EK worker ko milta hai.
	worker := func() {
		// Tell WaitGroup this worker exited, even if a panic happens.
		// Hindi: Exit hote hi WaitGroup counter -1 karo.
		defer wg.Done()
		for idx := range idxCh {
			result, err := jobs[idx](ctx)
			if err != nil {
				// Record first error (which cancels ctx) and keep draining until idxCh closes.
				// Hindi: Pehla error save karo aur idxCh close hone tak safely drain karte raho.
				recordErr(err)
				continue
			}
			// Put the result directly in tray #idx (keeps original order).
			// Hindi: Result seedha uske index tray pe rakh do (order exact sahi rehta hai).
			results[idx] = result
		}
	}

	// Step 1: Launch all workers. Call wg.Add(1) BEFORE go so wg.Wait() cannot race.
	// Hindi: Step 1 — saare workers start karo. wg.Add(1) hamesha go se PEHLE.
	for range workers {
		wg.Add(1)
		go worker()
	}

	// Step 2: Dispatcher sends job indices one by one.
	// "dispatch:" is a labeled break (in Go since 1.0, NOT goto) that exits the outer
	// for loop from inside select; a plain break would only exit select.
	// Hindi: Step 2 — ek-ek job index bhejo. ctx cancel ho to break dispatch poora for loop rokta hai.
dispatch:
	for i := range jobs {
		select {
		case idxCh <- i:
		case <-ctx.Done():
			break dispatch
		}
	}
	// Closing idxCh tells workers "no more jobs coming!" so their range loop exits (no leak).
	// Hindi: Workers ko batao "ab aur jobs nahi hain" taaki woh exit kar sakein (no leak).
	close(idxCh)

	// Step 3: Wait until every started worker has finished.
	// Hindi: Step 3 — saare workers ke bahar aane ka wait karo.
	wg.Wait()

	// Check firstErr BEFORE ctx.Err() so a real job error isn't masked by context.Canceled.
	// Hindi: firstErr pehle check karo taaki asli error context.Canceled ke peeche chhup na jaye.
	if firstErr != nil {
		return nil, firstErr
	}

	// Handles the case where the caller's parent ctx canceled before any job failed.
	// Hindi: Agar parent context ne cancel kiya tha to woh error return karo.
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return results, nil
}
