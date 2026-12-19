# Drill 1: Bounded Worker Pool

Implement `Run` in [`pool.go`](pool.go) so every test in [`pool_test.go`](pool_test.go) passes under `-race`.

## Prompt

Given `workers` count and a slice of `jobs`, run each job across at most `workers` goroutines and return the results in the **same index order** as `jobs`.

## Requirements

1. Return an error if `workers <= 0`.
2. Empty `jobs` returns an empty slice and `nil` error (no goroutines needed).
3. Never run more than `workers` jobs concurrently.
4. If `ctx` is canceled, stop dispatching new jobs, wait for running workers to exit, and return `ctx.Err()` (or the first error that triggered cancellation).
5. If any job returns a non-nil error:
   - cancel the shared context so other workers can stop early,
   - wait for **all** started goroutines to exit (no leaks),
   - return that error.
6. Safe under `go test -race ./...`.

## Run

```bash
go test -race -v ./...
go vet ./...
```

When your tests pass, say **done** and I'll review it and grill you on it like an interviewer.

## Hindi (Roman)

`workers` count aur `jobs` slice diya gaya hai. Zyada se zyada `workers` goroutines ek saath chala ke saare jobs execute karo aur results ko **usi order** me return karo jis order me `jobs` aaye the.

- `workers <= 0` pe error return karo.
- `jobs` khaali ho to empty slice aur `nil` error return karo (goroutines mat banao).
- Ek time pe `workers` se zyada jobs parallel nahi chalne chahiye.
- `ctx` cancel ho to naye jobs bhejna band karo, chal rahe workers ke khatam hone ka wait karo, aur error return karo.
- Kisi ek job me error aaye to shared `ctx` cancel karo, saare started goroutines ke exit hone ka wait karo (no leak), aur wahi pehla error return karo.
- `go test -race -v ./...` pass hona chahiye.
