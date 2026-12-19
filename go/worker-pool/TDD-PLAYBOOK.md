# Worker Pool — Timed TDD Playbook (20–25 min Interview Pace)

Why interviewers say "takes too much time": writing every test up front before any code runs slows you down and invites overthinking. Fast, **one-behavior-at-a-time red-green loops** show TDD *and* keep you fast.

## The 5-round pace

| Time | Test (Red) | Smallest Code (Green) | Command |
| --- | --- | --- | --- |
| **0–2 min** | — | State contract & edge cases out loud: invalid workers, empty jobs, ordering, bounded concurrency, first error cancels siblings, parent ctx cancel, no leaks. | — |
| **2–6 min** | 1 test: runs jobs in order + caps concurrency | Pre-allocated `results`, `idxCh := make(chan int)`, `workers` goroutines, `wg`, send all indices, `close(idxCh)`, `wg.Wait()`. | `go test -race ./...` |
| **6–9 min** | `workers <= 0` and empty `jobs` | Add the 2 early guards + cap `workers` to `len(jobs)`. | `go test -race ./...` |
| **9–15 min** | Job returns error → cancels siblings, waits, returns that error | Add `context.WithCancel` + `defer cancel()`, local `sync.Once` + `firstErr`, check `firstErr` first. | `go test -race ./...` |
| **15–20 min** | Parent `ctx` canceled → stops dispatching early, returns `ctx.Err()` | Wrap send in `select { case idxCh <- i: case <-ctx.Done(): break dispatch }`, check `ctx.Err()`. | `go test -race ./...` |
| **20–25 min** | Optional: panic recovery / cleanup | Explain trade-offs out loud (or add `recover()` if asked). | `go vet ./...` |

## Speed habits for muscle memory

- **Start with the happy path first.** Don't spend 10 minutes perfecting edge-case tests before anything compiles.
- **Name your 4 building blocks out loud before typing:** `results` slice, local `sync.Once`/`firstErr`, unbuffered `idxCh`, `wg.Wait()`.
- **One test = one failure reason.** Short, boring tests beat clever ones.
- **Run `go test -race ./...` after every round.** Seeing green every 4 minutes keeps panic down.

## Hindi (Roman)

Interview me "takes too much time" isliye bolte hain kyunki hum pehle hi saare complex tests likhne lag jate hain bina code chalaye. Fast **ek-ek behavior wala Red-Green loop** dikhao:

1. **0–2 min:** Edge cases bolke bata do (invalid workers, empty, order, concurrency limit, error pe cancel, ctx cancel, no leak).
2. **2–6 min:** Pehle sirf happy-path test (order + concurrency) likho aur basic pool chala ke green karo.
3. **6–9 min:** `workers <= 0` aur empty jobs ka test → 2 guards add karo.
4. **9–15 min:** Job error pe sibling cancel + wait ka test → `context.WithCancel` + local `sync.Once`/`firstErr` add karo.
5. **15–20 min:** Parent `ctx` cancel ka test → `select` + `break dispatch` add karo.
6. **20–25 min:** `go test -race ./...` aur `go vet ./...` pass karke panic handling/trade-offs explain karo.

Har 4 minute me green test dikhne se speed aur confidence dono badhte hain.
