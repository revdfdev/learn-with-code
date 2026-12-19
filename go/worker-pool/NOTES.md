# Worker Pool — Study Notes

Running log of concepts and bugs from building [`pool.go`](pool.go). New to a term? Check [`GLOSSARY.md`](GLOSSARY.md) (English + Roman Hindi).

## 1. Guards before allocating resources
- Check `workers <= 0` and `len(jobs) == 0` **before** calling `context.WithCancel(ctx)`.
- Cap `workers` at `len(jobs)` so you don't spawn idle goroutines.
- **Hindi:** `context.WithCancel(ctx)` call karne se pehle hi `workers <= 0` aur `len(jobs) == 0` check kar lo. `workers` ko `len(jobs)` pe cap karo taaki faltu idle goroutines na banen.

## 2. `context.WithCancel(ctx)` + `defer cancel()`
- Creates a **child** cancellable context.
  - Calling `cancel()` cancels our child `ctx` only — it does **not** cancel the caller's parent `ctx`.
  - If the parent `ctx` cancels, it automatically propagates down to our child `ctx`.
- `defer cancel()` guarantees the child context is canceled and detached from its parent when `Run` exits (prevents leaks; `go vet` also checks for this).
- **Hindi:** Yeh ek **child** cancellable context banata hai. `cancel()` call karne se sirf humara child `ctx` cancel hota hai, caller ka parent `ctx` nahi. Lekin agar parent cancel ho, to humara child bhi automatically cancel ho jata hai. `defer cancel()` ensure karta hai ki `Run` exit hone par context clean up ho jaye aur leak na ho.

## 3. Slice vs channel for `results`
- `results := make([]T, len(jobs))` is a **slice**, not a channel (no send/receive/close).
- Why writing `results[idx] = val` from multiple goroutines is race-free with **no mutex**:
  - The backing array is allocated once up front and we never `append`, so it never moves/reallocates.
  - Each worker owns a unique index `idx`, so two workers never write to the same element.
  - `wg.Wait()` finishes before `Run` reads or returns `results`.
- **Hindi:** `results := make([]T, len(jobs))` ek **slice** hai, channel nahi. Multiple goroutines bina mutex ke `results[idx] = val` isliye likh sakte hain kyunki backing array pehle hi fixed size me ban chuka hai (hum `append` nahi kar rahe), har worker ka alag unique index `idx` hai, aur `wg.Wait()` ke baad hi hum `results` return karte hain.

## 4. `sync.Once` scope: local vs package-level
- **Package-level `sync.Once` / `firstErr` is a bug** for `Run`:
  - It is shared across *every* call for the lifetime of the process.
  - Once one call fails with `boom`, `errorOnce` stays done forever and future healthy calls still see `firstErr == boom`.
  - Concurrent calls to `Run` race/interfere with each other.
- **Function-local `sync.Once` / `firstErr`** gives every call to `Run` its own fresh state.
- Reserve package-level `sync.Once` for true one-time process-wide setup (e.g., loading config once).
- **Hindi:** `errorOnce` aur `firstErr` ko package level pe rakhna bug hai kyunki woh poore program ki har `Run` call ke beech share ho jate hain. Ek baar koi call `boom` pe fail hui to aage ki saari healthy calls ko bhi wahi purana error milega. Inhe `Run` ke **andar** rakho taaki har call ko apni fresh copy mile. Package-level `sync.Once` sirf one-time global setup (jaise config load karna) ke liye use hota hai.

## 5. Why `recordErr` is a closure
```go
recordErr := func(err error) {
	errorOnce.Do(func() {
		firstErr = err
		cancel()
	})
}
```
- Captures `errorOnce`, `firstErr`, and `cancel` from `Run`.
- If 4 workers fail at the same time:
  - First worker runs the body: saves `firstErr = err` and calls `cancel()`.
  - Other 3 workers skip it safely (no overwriting `firstErr`, no data race).
- **Hindi:** `recordErr` ek chhota helper function (closure) hai jo `Run` ke `errorOnce`, `firstErr`, aur `cancel` ko capture karta hai. Agar 4 workers ek saath fail ho jayein, to sirf pehla worker `firstErr` save karega aur `cancel()` call karega; baaki 3 safely skip ho jayenge — koi overwrite ya data race nahi.

## 6. Dispatcher, unbuffered channel, closing, and waiting
- **Unbuffered `idxCh := make(chan int)`:** dispatcher only hands off the next job when a worker is actually free. Prevents queuing dozens of jobs after `ctx` cancels.
- **`select { case idxCh <- i: case <-ctx.Done(): break dispatch }`:** stops dispatching immediately when `ctx` cancels.
- **`close(idxCh)`:** signals workers that no more jobs are coming so `for idx := range idxCh` exits instead of leaking forever.
- **`wg.Wait()` before returning:** guarantees zero goroutines are still running when `Run` returns.
- **Check `firstErr` before `ctx.Err()`:** when a job error triggers `cancel()`, `ctx.Err()` becomes `context.Canceled`. Checking `firstErr` first preserves the real error instead of masking it with `context canceled`.
- **Hindi:** Unbuffered `idxCh` se dispatcher agla job tabhi deta hai jab koi worker free ho. `select` ke saath `ctx.Done()` check karne se cancellation pe turant ruk jata hai. `close(idxCh)` workers ko batata hai ki ab aur jobs nahi hain, warna woh forever wait karke leak ho jayenge. Return se pehle `wg.Wait()` zaroori hai taaki koi goroutine background me chalti na reh jaye. Aur `firstErr` ko `ctx.Err()` se pehle check karo taaki asli error (`boom`) chhup na jaye.

## 7. Bugs spotted in the earlier autogenerated version
1. `queue` was never closed → permanent goroutine leak on every call.
2. No `sync.WaitGroup` → returned while workers were still running.
3. On `<-ctx.Done()`, returned `ctx.Err()` instead of `firstErr` → threw away `boom`.
4. Pre-buffered all jobs in `queue` without checking `ctx.Err()` → dispatched 22 jobs after timeout.
5. `context.WithCancel` ran before guards → wasted allocation on invalid/empty input.
6. Used an unnecessary buffered `out` channel when direct index writes into `results` are simpler and race-free.
7. Named input struct `jobResult` (misleading).
8. Returned partial `results` alongside a non-nil error instead of `nil, firstErr`.
- **Hindi:** Purane autogenerated code me 8 galtiyan thi: `queue` kabhi close nahi hua (leak), `wg.Wait()` missing tha, `ctx.Done()` pe asli error (`boom`) chhod ke `ctx.Err()` return kar diya, saare jobs pehle hi buffer me daal diye (timeout ke baad bhi 22 jobs chal gaye), guards se pehle context bana diya, faltu `out` channel use kiya, `jobResult` naam ulta tha, aur error ke saath partial `results` return kar diya.

## 8. Why `idxCh := make(chan int)` instead of `chan Job[T]` or a buffered channel?
- **Why a channel of `int` (the job index)?**
  - Each worker needs two things: which job to run (`jobs[idx]`) and where to put the answer (`results[idx]`).
  - Sending just the index `idx` gives the worker both without wrapping them in an extra struct.
- **Why unbuffered (no size argument)?**
  - An unbuffered channel only completes a send (`idxCh <- i`) when a worker is **actively waiting** to receive (`for idx := range idxCh`).
  - That gives automatic backpressure: if all `workers` are busy, the dispatcher pauses at `select { case idxCh <- i: case <-ctx.Done(): break dispatch }`.
  - If `ctx` cancels while the dispatcher is waiting, it stops immediately without handing out a queue of extra jobs.
- **Hindi:** `chan int` (job ka index) isliye bhejte hain kyunki us ek number se worker ko dono mil jate hain: kaunsa job chalana hai (`jobs[idx]`) aur result kahan rakhna hai (`results[idx]`) — alag struct ki zarurat nahi. Aur channel unbuffered isliye hai taaki jab saare workers busy hon to dispatcher pause ho jaye (automatic backpressure); jaise hi `ctx` cancel ho, woh turant ruk jata hai.

## 9. How does a shared channel prevent two workers from running the same job?
- A Go channel is a **point-to-point queue, not a broadcast**.
- Every value sent (`idxCh <- i`) is pulled by **exactly one** worker. Once that worker receives `i`, `i` is gone from the channel.
- So even with 10 workers reading from the same `idxCh`, each index `0, 1, 2, ...` is processed exactly once.
- **Hindi:** Go channel **broadcast nahi karta** — ek queue ki tarah kaam karta hai. `idxCh <- i` se bheja gaya har number **sirf ek hi worker** ko milta hai. Jaise hi ek worker `idx` utha leta hai, woh channel se gayab ho jata hai. Isliye koi bhi job do baar execute nahi hota.

## 10. Real-world workers & `return` vs `continue` on error
- In real code, the functions inside `jobs` do the actual work (DB queries, HTTP API calls, file parsing). The worker pool itself stays generic: it only manages concurrency, `ctx`, ordering, and cancellation.
- **`continue` vs `return` inside `worker`:**
  - `continue` keeps the worker draining `idxCh` until the dispatcher closes it — safer against deadlocks if a send is already in flight.
  - Because `recordErr` calls `cancel()` and our dispatcher uses `select` with `<-ctx.Done()`, `return` won't deadlock *here*, but `continue` is the safer habit.
- **Hindi:** Real apps me DB call ya API call `jobs[idx](ctx)` ke andar hi hoti hai; worker pool sirf concurrency, `ctx`, aur order sambhalta hai. Worker ke andar error pe `return` ki jagah `continue` zyada safe habit hai taaki worker `idxCh` close hone tak cleanly drain kare aur deadlock ka risk na rahe.

## 11. What is `dispatch:` (labeled `break`) and which Go version added it?
- `dispatch:` is a **loop label**, available since **Go 1.0** (not a new feature).
- **Why it's needed:** inside a `select`, a plain `break` only exits the `select` — **not** the outer `for` loop.
  - Without `dispatch:`, hitting `case <-ctx.Done(): break` would just move on to the next `i` and keep looping through all jobs.
  - `break dispatch` jumps straight out of the outer `for i := range jobs` loop to `close(idxCh)`.
- Note: `for range workers` (ranging over an integer) *is* newer — added in **Go 1.22**.
- **Hindi:** `dispatch:` ek **loop label** hai jo **Go 1.0** se hi exist karta hai. `select` ke andar plain `break` sirf `select` se bahar nikalta hai, outer `for` loop se nahi. `break dispatch` seedha poore `for i := range jobs` loop ko rok kar `close(idxCh)` pe aa jata hai. (Aur `for range workers` wala syntax Go 1.22 me aaya tha.)

## 12. "Should labeled `break` be avoided?" (`break dispatch` vs `goto`)
- People usually warn against **`goto`** (arbitrary jumps that create spaghetti code), not labeled `break`.
- **Labeled `break` is idiomatic Go** — used throughout the Go standard library. It can only exit an enclosing `for`, `switch`, or `select`, so control flow stays easy to follow.
- **Alternative without a label:** put the dispatch loop in a helper function (or `func() { ... }()`) and use `return` on `<-ctx.Done()`.
- **Hindi:** Log generally **`goto`** se mana karte hain (jo kahin bhi jump karke code uljha deta hai). **Labeled `break` idiomatic Go hai** aur standard library me bhi use hota hai — yeh sirf apne enclosing `for`/`switch`/`select` se bahar nikalta hai. Agar label nahi chahiye to dispatch loop ko ek chhote helper function me daal ke `ctx.Done()` pe seedha `return` kar do.
