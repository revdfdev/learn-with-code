# Worker Pool — Code Snapshots

Snapshots of [`pool.go`](pool.go) as you write and refine it (stored in markdown so `go test ./...` doesn't try to compile incomplete drafts).

## Snapshot 1 — Guards, context, slice, package-level `sync.Once` (bug spotted)

```go
package workerpool

import (
	"context"
	"errors"
	"sync"
)

// I declared it here, I normally do sync one's here.
var (
	errorOnce sync.Once
	firstErr  error
)

// Job executes a unit of work and returns its result or an error.
type Job[T any] func(ctx context.Context) (T, error)

// ErrInvalidWorkers is returned when workers <= 0.
var ErrInvalidWorkers = errors.New("workers must be greater than zero")

// Run executes jobs using at most workers concurrent goroutines and returns
// results in the same order as jobs.
func Run[T any](ctx context.Context, workers int, jobs []Job[T]) ([]T, error) {
	if workers <= 0 {
		return nil, ErrInvalidWorkers
	}

	if len(jobs) == 0 {
		return []T{}, nil
	}

	// this is creating a cancellable context with the proivided context.
	// I know the mechanism of this
	// helps to  cancel the context when the function exists ?
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// this is verifying that the number of workers is not greater than the number of jobs.
	// and if greater than the number of jobs,
	// it sets the number of workers to the number of jobs.
	if workers > len(jobs) {
		workers = len(jobs)
	}

	// this is the declaration of the results slice, which will hold the results of the jobs.
	results := make([]T, len(jobs))

	// this i did not understand.
	recordErr := func(err error) {
		errorOnce.Do(func() {
			firstErr = err
			cancel()
		})
	}

}
```

## Snapshot 2 — Added `idxCh` and `wg` (question: why `idxCh`?)

```go
	// why  this declaration ?
	idxCh := make(chan int)

	// i get the wait group, it is used to wait for all the workers to finish their jobs.
	var wg sync.WaitGroup
}
```

## Hindi (Roman)

Is file me [`pool.go`](pool.go) ke aapke likhe hue snapshots saved hain (markdown me isliye rakhe hain taaki `go test ./...` adhure drafts ko compile karne ki koshish na kare).
- **Snapshot 1:** Guards, child context, `results` slice, aur `recordErr` likha — bug pakda gaya ki `errorOnce`/`firstErr` package level pe the.
- **Snapshot 2:** `idxCh` aur `wg` add kiya — sawal tha ki `idxCh` unbuffered `chan int` kyun hai (jawab [`NOTES.md`](NOTES.md) section 8 me hai).

## Snapshot 3 — Moved `errorOnce`/`firstErr` inside `Run`, added `worker` and `for range workers`

```go
	var (
		errorOnce sync.Once
		firstErr  error
	)

	worker := func() {
		defer wg.Done()
		for idx := range idxCh {
			result, err := jobs[idx](ctx)
			if err != nil {
				recordErr(err)
				return // note: continue is safer so workers always drain until idxCh closes
			}
			results[idx] = result
		}
	}

	for range workers {
		wg.Add(1)
		go worker()
	}
}
```

## Snapshot 4 — Complete & passing (`go test -race -v ./...` + `go vet ./...`)

All 6 tests pass under `-race`. Question asked: what is `dispatch:` and which Go version added it?

```go
	// why  this what is this dispatch  seperate and which version it came and what id does ?
dispatch:
	for i := range jobs {
		select {
		case idxCh <- i:
		case <-ctx.Done():
			break dispatch
		}
	}
	close(idxCh)

	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	return results, nil
}
```
