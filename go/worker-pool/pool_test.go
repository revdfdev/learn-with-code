package workerpool

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunInvalidWorkers(t *testing.T) {
	for _, w := range []int{0, -1, -10} {
		if _, err := Run[int](context.Background(), w, nil); !errors.Is(err, ErrInvalidWorkers) {
			t.Fatalf("workers=%d: got err=%v, want %v", w, err, ErrInvalidWorkers)
		}
	}
}

func TestRunEmptyJobs(t *testing.T) {
	got, err := Run[int](context.Background(), 3, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d results, want 0", len(got))
	}
}

func TestRunPreservesOrder(t *testing.T) {
	n := 12
	jobs := make([]Job[int], n)
	for i := range n {
		idx := i
		jobs[i] = func(ctx context.Context) (int, error) {
			// Reverse sleep so later jobs finish earlier.
			time.Sleep(time.Duration(n-idx) * 2 * time.Millisecond)
			return idx * 10, nil
		}
	}

	got, err := Run(context.Background(), 4, jobs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != n {
		t.Fatalf("got len=%d, want %d", len(got), n)
	}
	for i := range n {
		if got[i] != i*10 {
			t.Fatalf("index %d: got %d, want %d", i, got[i], i*10)
		}
	}
}

func TestRunBoundsConcurrency(t *testing.T) {
	const (
		maxWorkers = 3
		totalJobs  = 20
	)
	var active, peak atomic.Int32

	jobs := make([]Job[int], totalJobs)
	for i := range totalJobs {
		idx := i
		jobs[i] = func(ctx context.Context) (int, error) {
			cur := active.Add(1)
			defer active.Add(-1)
			for {
				p := peak.Load()
				if cur <= p || peak.CompareAndSwap(p, cur) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			return idx, nil
		}
	}

	if _, err := Run(context.Background(), maxWorkers, jobs); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := peak.Load(); got > maxWorkers {
		t.Fatalf("peak concurrency %d exceeded limit %d", got, maxWorkers)
	}
	if got := peak.Load(); got < 2 {
		t.Fatalf("peak concurrency %d suggests jobs did not run concurrently", got)
	}
}

func TestRunCancelsOnJobErrorAndWaits(t *testing.T) {
	sentinel := errors.New("boom")
	var canceledSeen atomic.Bool
	var stillRunning atomic.Int32

	jobs := make([]Job[int], 10)
	for i := range jobs {
		idx := i
		jobs[i] = func(ctx context.Context) (int, error) {
			stillRunning.Add(1)
			defer stillRunning.Add(-1)

			if idx == 0 {
				time.Sleep(10 * time.Millisecond)
				return 0, sentinel
			}
			select {
			case <-ctx.Done():
				canceledSeen.Store(true)
				time.Sleep(15 * time.Millisecond)
				return 0, ctx.Err()
			case <-time.After(2 * time.Second):
				return idx, nil
			}
		}
	}

	_, err := Run(context.Background(), 4, jobs)
	if !errors.Is(err, sentinel) {
		t.Fatalf("got err=%v, want %v", err, sentinel)
	}
	if got := stillRunning.Load(); got != 0 {
		t.Fatalf("returned while %d job(s) were still running", got)
	}
	if !canceledSeen.Load() {
		t.Fatalf("expected sibling jobs to observe context cancellation")
	}
}

func TestRunContextCanceled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	var started atomic.Int32
	jobs := make([]Job[int], 50)
	for i := range jobs {
		jobs[i] = func(ctx context.Context) (int, error) {
			started.Add(1)
			<-ctx.Done()
			return 0, ctx.Err()
		}
	}

	_, err := Run(ctx, 2, jobs)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err=%v, want %v", err, context.DeadlineExceeded)
	}
	if got := started.Load(); got > 4 {
		t.Fatalf("dispatched %d jobs after cancellation, expected early stop", got)
	}
}
