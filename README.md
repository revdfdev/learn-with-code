# learn-with-code

Practical interview prep, concurrency drills, open-source readiness notes, and a publishable Go workbook (*Rebuilding Go Muscle Memory*) — written after a year of AI-assisted coding to rebuild real hand-typed muscle memory.

> Work in progress. The Go track and workbook are active; other language tracks are outlines for now.

## Featured Book — *Rebuilding Go Muscle Memory*

Every chapter pairs a plain analogy, a 15-line core example, a **"looks clean, actually broken" AI-generated snippet** with bug teardowns, a `-race`-verified interview version, and a timed TDD loop.

- **[Book Overview & 12-Chapter Roadmap](go/book/README.md)**
- **[English Edition](go/book/en/SUMMARY.md)** — [Preface](go/book/en/00-preface.md) · [01. Worker Pool](go/book/en/01-worker-pool.md) · [02. Rate Limiter](go/book/en/02-rate-limiter.md)
- **[Hinglish Edition (Roman Hindi)](go/book/hinglish/SUMMARY.md)** — [Preface](go/book/hinglish/00-preface.md) · [01. Worker Pool](go/book/hinglish/01-worker-pool.md) · [02. Rate Limiter](go/book/hinglish/02-rate-limiter.md)

## Quick Start (Go Drills)

```bash
# Run the 15-line basic worker pool
cd go/worker-pool-basic && go run -race .

# Test the full worker pool
cd go/worker-pool && go test -race -v ./... && go vet ./...

# Test the lazy token-bucket rate limiter
cd go/rate-limiter && go test -race -v ./... && go vet ./...
```

## Tracks

| Track | Focus | Status |
| --- | --- | --- |
| [`go/`](go/README.md) | Concurrency (worker pool, rate limiter), context, errors, testing | Active |
| [`rust/`](rust/README.md) | Ownership, lifetimes, traits, async, `Send`/`Sync` | Planned |
| [`ocaml/`](ocaml/README.md) | ADTs, pattern matching, modules/functors, type inference | Planned |
| [`beam/`](beam/README.md) | Erlang / Elixir / Gleam — processes, OTP, fault tolerance | Planned |
| [`cpp/`](cpp/README.md) | RAII, move semantics, memory layout, templates, sanitizers | Planned |
| [`lang-dev/`](lang-dev/README.md) | Lexer, parser, evaluator, bytecode VM, type checker | Planned |
| [`oss-notes/`](oss-notes/README.md) | Reading unfamiliar repos, minimal diffs, PR etiquette | Planned |

## Repository Rules

- Every Go drill snippet in `go/book/` is backed by a runnable module verified with `go vet ./...` and `go test -race ./...`.
- Open-source practice repos are cloned outside this workspace so this repo stays small and focused.

## Hindi (Roman)

Yeh repo interview prep, Go concurrency drills, open-source readiness, aur publishable Go workbook (*Rebuilding Go Muscle Memory* — English aur Hinglish dono editions) ke liye hai. Abhi `go/` track aur pehle 2 chapters active hain; baaki languages ke folders aage ke liye ready hain.
