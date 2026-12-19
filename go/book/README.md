# Rebuilding Go Muscle Memory

A practical workbook for Go developers recovering from a break or a year of AI-assisted / vibe coding — focused on **12 real patterns**, tested with `go test -race ./...`, and built around one honest hook:

> *Here is the AI-generated code that compiles cleanly — and the real bugs hiding inside it.*

## Editions

- **[English Edition](en/SUMMARY.md)** — clean, standalone English prose.
- **[Hinglish Edition (Roman Hindi)](hinglish/SUMMARY.md)** — the same book written in natural Roman Hindi for faster intuition.

## Planned 12-Chapter Outline (Book 1)

| # | Chapter | Status |
| --- | --- | --- |
| 01 | Bounded Worker Pool | Drafted |
| 02 | Rate Limiter (Token Bucket) | Drafted |
| 03 | Graceful HTTP Shutdown | Planned |
| 04 | Context & Timeouts | Planned |
| 05 | Interfaces, Nil Traps & Errors | Planned |
| 06 | Slices, Maps & Memory Gotchas | Planned |
| 07 | Retry, Jitter & Exponential Backoff | Planned |
| 08 | Bounded LRU Cache | Planned |
| 09 | HTTP Middleware & Timeouts | Planned |
| 10 | Table-Driven & Deterministic Testing | Planned |
| 11 | Detecting Leaks & Data Races | Planned |
| 12 | Reading & Patching Real Go OSS Repos | Planned |

## Publishing format

Each edition already has an `mdBook`-compatible `SUMMARY.md`:
- Free web book: `mdbook build` → GitHub Pages.
- PDF / EPUB (Leanpub / Gumroad): Pandoc from the same Markdown chapters.

Companion runnable code lives beside this folder in `go/worker-pool-basic/`, `go/worker-pool/`, `go/rate-limiter-basic/`, and `go/rate-limiter/`.
