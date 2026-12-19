package workerpoolretry

import (
	"context"
	"errors"
	"sync"
)

// Job is a function type representing one unit of work (DB query, API call, etc.).
// Hindi: Job ek function type hai jo ek kaam (DB query, API call, etc.) karta hai.
type Job[T any] func(ctx context.Context) (T, error)

// ErrInvalidWorkers is returned when workers <= 0.
// Hindi: Agar workers 0 ya negative ho to yeh error return hota hai.
var ErrInvalidWorkers = errors.New("workers must be greater than zero")

func Run[T any](ctx context.Context, workers int, jobs []Job[T]) ([]T, error) {
	// Guard 1: fail fast if worker count is invalid (no goroutines created).
	// Hindi: Pehle hi check karo ki workers valid hai ya nahi.
	if workers <= 0 {
		return nil, ErrInvalidWorkers
	}

	// Guard 2: nothing to run, return empty slice immediately.
	// Hindi: Agar jobs khaali hain to seedha empty slice return kar do.
	if len(jobs) == 0 {
		return []T{}, nil
	}

	// Create a child cancellable context (like a kitchen stop alarm).
	// Canceling it stops sibling workers without canceling the caller's parent ctx.
	// defer cancel() cleans it up when Run exits so it never leaks.
	// Hindi: Child context banao (kitchen stop alarm). defer cancel() exit pe clean up karta hai.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Don't start more workers than jobs (no idle chefs).
	// Hindi: Jobs se zyada workers start mat karo.
	if workers > len(jobs) {
		workers = len(jobs)
	}

	// Fixed-size slice = numbered serving trays (#0, #1, ...).
	// Each job writes only to its own index, so no mutex is needed.
	// Hindi: Numbered trays wala slice. Har worker apna alag index likhta hai (no mutex needed).
	results := make([]T, len(jobs))

	// Local to this call of Run (never package-level) so calls don't share errors.
	// Hindi: Function ke andar rakha hai taaki har call ko fresh copy mile.
	var (
		once     sync.Once
		firstErr error
	)

	// Save ONLY the first error and ring the stop alarm (cancel) once.
	// Hindi: Sirf pehla error safely save karo aur ek hi baar cancel() call karo.
	recordErr := func(err error) {
		once.Do(func() {
			firstErr = err
			cancel()
		})
	}

	// Unbuffered channel of job indices (manager hands one ticket to a free chef).
	// Hindi: Unbuffered channel jo ek-ek karke job index free worker ko deta hai.
	idxCh := make(chan int)

	// Counts how many workers are still running.
	// Hindi: Ginta hai ki kitne workers abhi chal rahe hain.
	var wg sync.WaitGroup

	// One worker = one chef taking orders from idxCh until it closes.
	// Hindi: Ek worker = ek chef jo idxCh close hone tak jobs uthata hai.
	worker := func() {
		// Tell WaitGroup this worker exited, even if a panic happens.
		// Hindi: Exit hote hi WaitGroup counter -1 karo.
		defer wg.Done()

		// Each index is received by ONLY ONE worker (never duplicated).
		// Hindi: Har job index sirf EK hi worker ko milta hai.
		for idx := range idxCh {
			result, err := jobs[idx](ctx)
			if err != nil {
				// Save first error (which cancels ctx) and keep draining until idxCh closes.
				// Hindi: Pehla error save karo (jo ctx cancel karta hai) aur loop chalte rehne do jab tak idxCh close na ho.
				recordErr(err)
				continue
			}
			// Put the result directly in tray #idx (keeps original order).
			// Hindi: Result seedha uske index tray pe rakh do (order sahi rehta hai).
			results[idx] = result
		}
	}

	// Step 1: Launch all workers. Always call wg.Add(1) BEFORE go.
	// Hindi: Step 1 — saare workers start karo. wg.Add(1) hamesha go se PEHLE.
	for range workers {
		wg.Add(1)
		go worker()
	}

	// Step 2: Dispatcher hands out job indices one by one.
	// "dispatch:" is a loop label (Go 1.0) so break exits the for loop, not just select.
	// Hindi: Step 2 — ek-ek job index bhejo. ctx cancel ho to break dispatch poora loop rokta hai.
dispatch:
	for idx := range jobs {
		select {
		case <-ctx.Done():
			break dispatch
		case idxCh <- idx:
		}
	}

	// Tell all workers "no more jobs coming!" so their range loop exits (no leak).
	// Hindi: Workers ko batao "ab aur jobs nahi hain" taaki woh exit kar sakein.
	close(idxCh)

	// Step 3: Wait until every started worker has finished.
	// Hindi: Step 3 — saare workers ke bahar aane ka wait karo.
	wg.Wait()

	// Check firstErr BEFORE ctx.Err() so the real job error isn't hidden by context.Canceled.
	// Hindi: firstErr pehle check karo taaki asli error chhup na jaye.
	if firstErr != nil {
		return nil, firstErr
	}

	// Handles the case where the caller's parent ctx canceled before any job failed.
	// Hindi: Agar parent context ne cancel kiya tha to woh error return karo.
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return results, firstErr
}
