# learn-with-code

Project facts only. Global rules come from `~/agent-config/AGENTS.md`.

## Purpose
Interview prep, open-source readiness, language design (`lang-dev/`), and the publishable Go workbook (`go/book/`).

## Layout
- `go/` — active primary track (interviews first)
  - `go/book/` — publishable workbook (*Rebuilding Go Muscle Memory*), mdBook-ready
    - `go/book/en/` — English edition
    - `go/book/hinglish/` — Roman Hindi (Hinglish) edition
  - `go/worker-pool-basic/`, `go/worker-pool/`, `go/worker-pool-retry/` — Chapter 01
  - `go/rate-limiter-basic/`, `go/rate-limiter/`, `go/rate-limiter-retry/` — Chapter 02
- `rust/`, `beam/` (Erlang, Elixir, Gleam), `ocaml/`, `cpp/`, `lang-dev/`, `oss-notes/` — planned tracks (README outlines only right now)
- `.agents/` — session handoffs, retros, and registers (keep committed)

## Conventions
- The user writes drill code by hand to rebuild muscle memory; coach step-by-step and save snapshots only when asked.
- Keep notes, glossaries, and inline learning comments in English + Roman Hindi (Hinglish).
- Book chapters in `go/book/en/` and `go/book/hinglish/` stay clean and standalone (no mixed drafts); every code snippet must match a verified runnable folder.
- Store draft code snapshots in markdown (e.g., `SNAPSHOTS.md`), not `.go` files, so `go test ./...` stays clean.
- Clone real open-source repos outside this workspace.

## Check commands
Run inside each Go module folder (`go/worker-pool`, `go/worker-pool-retry`, `go/rate-limiter`, etc.):

```bash
gofmt -l .
go vet ./...
go test -race -v ./...
```
