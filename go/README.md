# Go

Workbook (English + Roman Hindi): [`book/README.md`](book/README.md)

## Interview topics

- Scheduler (GMP model), goroutine leaks, and graceful shutdown with `context`.
- Channels (buffered vs unbuffered, close semantics, `select`) vs `sync.Mutex` / `sync.RWMutex` / `atomic`.
- Interfaces (implicit satisfaction, nil interface vs typed nil), struct embedding.
- Error wrapping (`%w`, `errors.Is`, `errors.As`) and sentinel errors.
- Slices (length vs capacity, backing-array sharing), maps (not safe for concurrent writes), escape analysis, GC basics.
- Race detector (`go test -race`), table-driven tests, benchmarks, `pprof`.

## Drills

- [ ] Worker pool with bounded concurrency, cancellation, and error propagation.
- [ ] In-memory rate limiter (token bucket or sliding window) with tests under `-race`.
- [ ] Minimal HTTP service with timeouts, structured errors, and graceful shutdown.
- [ ] Read and summarize a small package from a Go OSS repo (e.g., `net/http` or a CLI tool).

## Check commands

```bash
go test -race ./...
go vet ./...
```

## Hindi (Roman)

Go interview prep ke main topics: GMP scheduler, goroutine leaks aur `context` cancellation, channels vs mutex, interfaces (nil interface vs typed nil), error wrapping (`%w`, `errors.Is`, `errors.As`), slices/maps, escape analysis, GC, aur `go test -race`. Pehle drills khud likho aur har trade-off bolke samjhane ki practice karo.
