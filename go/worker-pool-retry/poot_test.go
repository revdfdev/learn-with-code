package workerpoolretry

import (
	"context"
	"testing"
)

func TestWorkerPoolRetry(t *testing.T) {
	jobs := []Job[int]{
		func(ctx context.Context) (int, error) {
			return 10, nil
		},
		func(ctx context.Context) (int, error) {
			return 20, nil
		},
		func(ctx context.Context) (int, error) {
			return 30, nil
		},
	}

	got, err := Run(context.Background(), 2, jobs)

	if err != nil {
		t.Fatalf("Run() returned an error: %v", err)
	}

	want := []int{10, 20, 30}

	if len(got) != len(want) {
		t.Fatalf("Run() returned %d results, want %d", len(got), len(want))
	}

	for i := range got {
		if got[i] != want[i] {
			t.Errorf("Run() returned result[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}
