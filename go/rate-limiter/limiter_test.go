package ratelimiter

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewInvalidConfig(t *testing.T) {
	for _, tc := range []struct {
		rate, capacity float64
	}{
		{0, 5},
		{-1, 5},
		{2, 0},
		{2, -3},
	} {
		if _, err := New(tc.rate, tc.capacity); !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("New(%v, %v): got err=%v, want %v", tc.rate, tc.capacity, err, ErrInvalidConfig)
		}
	}
}

func TestAllowBurst(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l, err := newWithClock(2, 3, func() time.Time { return now })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for i := range 3 {
		if !l.Allow() {
			t.Fatalf("call %d: got false, want true", i+1)
		}
	}
	if l.Allow() {
		t.Fatalf("call 4: got true, want false (jar should be empty)")
	}
}

func TestRefillAndCapAtCapacity(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l, err := newWithClock(2, 3, func() time.Time { return now })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Drain all 3 tokens.
	for range 3 {
		l.Allow()
	}

	// Advance 1 second -> 2 tokens drip in (rate = 2/sec).
	now = now.Add(1 * time.Second)
	if !l.Allow() || !l.Allow() {
		t.Fatalf("expected 2 tokens after 1s refill")
	}
	if l.Allow() {
		t.Fatalf("expected 3rd call to be denied after only 1s")
	}

	// Advance 10 minutes -> must cap at capacity (3), not 1200.
	now = now.Add(10 * time.Minute)
	for i := range 3 {
		if !l.Allow() {
			t.Fatalf("after long idle, call %d: got false, want true", i+1)
		}
	}
	if l.Allow() {
		t.Fatalf("after long idle, expected cap at capacity=3")
	}
}

func TestBackwardClockIgnored(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l, err := newWithClock(2, 2, func() time.Time { return now })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Jump clock backward 5 seconds; tokens must not go negative or drop.
	now = now.Add(-5 * time.Second)
	if !l.Allow() || !l.Allow() {
		t.Fatalf("backward clock jump should not remove existing tokens")
	}
}

func TestConcurrentAllowExactCount(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	const (
		capacity   = 5
		goroutines = 100
	)
	l, err := newWithClock(1, capacity, func() time.Time { return now })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var allowed atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // release all goroutines together / sabko ek saath chhodo
			if l.Allow() {
				allowed.Add(1)
			}
		}()
	}

	close(start)
	wg.Wait()

	if got := allowed.Load(); got != capacity {
		t.Fatalf("allowed=%d, want exactly %d", got, capacity)
	}
}
