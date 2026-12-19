# Worker Pool Retry — TDD Notes (English + Roman Hindi)

## 1. Go Testing Setup
- **`*_test.go` files:** Any file ending in `_test.go` is run by `go test` and excluded from production builds. Usually paired with its source file (e.g., `pool.go` ↔ `pool_test.go`).
- **Same package (`package workerpoolretry`):** Tests can access both exported (`Run`) and unexported functions. Using `package foo_test` instead tests only the public API from the outside.
- **Test function name:** Must start with `Test` + capital letter and take `(t *testing.T)` from the standard `"testing"` package.
- **`t.Fatalf` vs `t.Errorf`:**
  - `t.Fatalf(...)` marks the test failed and **stops immediately** (use when later checks can't run safely, like `err != nil` or wrong slice length).
  - `t.Errorf(...)` marks the test failed and **keeps going** (great inside a loop so you see every mismatched index).
- **`got` / `want`:** Standard Go naming — `got` is what your function returned, `want` is what you expected.
- **Command flags (`go test -race -v ./...`):**
  - `-race` enables the runtime data-race detector.
  - `-v` prints each test name and result.
  - `./...` means current folder and all subfolders.

### Hindi (Roman)
- Jo bhi file `_test.go` pe khatam hoti hai, Go use test file maanta hai (normal build me include nahi hoti).
- Function ka naam `Test` + capital letter se shuru hona chahiye aur parameter `(t *testing.T)` lena chahiye.
- `t.Fatalf` test ko fail karke **turant rok** deta hai; `t.Errorf` fail mark karke **aage chalta** rehta hai (loop me saari galtiyan ek saath dikhane ke liye achha hai).
- `got` = jo mila, `want` = jo chahiye tha.
- `-race` data race pakadta hai, `-v` har test ka naam print karta hai, `./...` saare packages run karta hai.

## 2. Line-by-line walkthrough of `poot_test.go`
- `jobs := []Job[int]{ ... }` — creates a slice of 3 `Job[int]` functions (each returns `10`, `20`, or `30` with `nil` error). Notice `Job[int]` plugs `int` in for the generic type `T`.
- `got, err := Run(context.Background(), 2, jobs)` — calls `Run` with a plain empty root context (`context.Background()`), `2` workers, and the 3 jobs.
- `if err != nil { t.Fatalf(...) }` — stops the test immediately if `Run` returned an unexpected error.
- `want := []int{10, 20, 30}` — defines the expected output slice in the same order as `jobs`.
- `if len(got) != len(want) { t.Fatalf(...) }` — checks length first and stops immediately if it's wrong (prevents out-of-bounds panic in the loop below).
- `for i := range got { if got[i] != want[i] { t.Errorf(...) } }` — compares each index one by one and reports *every* wrong value without stopping early.

### Hindi (Roman)
- `jobs := []Job[int]{ ... }` — 3 functions ka slice jo `10`, `20`, `30` aur `nil` error return karte hain (`T` ki jagah `int`).
- `got, err := Run(context.Background(), 2, jobs)` — `context.Background()` (empty base context), `2` workers, aur `jobs` pass karke `Run` call kiya.
- `if err != nil { t.Fatalf(...) }` — unexpected error aaye to test yahin rok do.
- `want := []int{10, 20, 30}` — expected result slice.
- `if len(got) != len(want) { t.Fatalf(...) }` — pehle length check karo taaki neeche loop me index out-of-range na ho.
- `for i := range got { ... t.Errorf(...) }` — har index match karo; koi mismatch ho to report karo par baaki indices bhi check karte raho.

## 3. Why is this worker pool longer than tutorial examples?
Basic tutorials (like *Go by Example*) only show ~20 lines because they **skip** real-world requirements:
- **Preserve order** → `results` slice indexed by `idx` (instead of a `results` channel that scrambles order).
- **Cancel on first error** → `context.WithCancel` + local `sync.Once` + `firstErr`.
- **Stop dispatching on cancel** → unbuffered `idxCh` + `select` with `<-ctx.Done()`.
- **Wait for exit / no leaks** → `close(idxCh)` + `wg.Wait()`.

In **real production Go**, you usually use `golang.org/x/sync/errgroup` (`errgroup.WithContext(ctx)` + `g.SetLimit(workers)`), which does almost the same thing in ~15 lines. Interviewers ask for the stdlib version to verify you understand channels, `WaitGroup`, `context`, and `sync.Once`.

### Hindi (Roman)
Tutorial wale worker pools (jaise *Go by Example*) sirf 20 line ke isliye hote hain kyunki woh errors, order, cancellation, aur goroutine leaks ignore kar dete hain. Production code me generally **`errgroup` (`SetLimit`)** use hota hai jo ~15 line me yeh sab kar deta hai. Interviews me stdlib wala version isliye puchte hain taaki check kar sakein ki aapko channels, `WaitGroup`, `context`, aur `sync.Once` sach me samajh aate hain ya nahi.

## 4. The 10-year-old analogy: A Pizza Kitchen
Imagine you run a pizza shop with **10 orders** (`jobs`) and **3 chefs** (`workers`):

| Code | Kitchen Analogy |
| --- | --- |
| `jobs` | 10 order tickets (`#0` to `#9`). |
| `workers` | 3 chefs — max 3 pizzas cooked at the same time. |
| `results` slice | A counter with **10 numbered trays** (`#0` to `#9`). Each chef puts Pizza `#idx` on Tray `#idx` directly — no fighting over trays, no lock needed, exact order preserved. |
| `idxCh` (unbuffered) | Manager holds the tickets and hands **one number** only when a chef is free and asks for it. |
| `ctx` + `cancel()` | The **kitchen stop-button / alarm**. |
| `once.Do` + `firstErr` | If Chef 1 burns a pizza (first error), they press the stop button **once** and write the reason on the board ("oven broke"). If Chef 2 also fails a second later, we keep the *first* reason. |
| `break dispatch` | Once the alarm rings, the manager stops handing out new tickets. |
| `close(idxCh)` | Manager shouts *"No more orders today!"* so chefs can go home instead of waiting forever. |
| `wg.Wait()` | Manager doesn't lock up and leave until **all 3 chefs** have walked out. |
| `if firstErr != nil` | Tell the owner *"oven broke"* (the real reason), not *"the alarm rang"* (`context.Canceled`). |

### Hindi (Roman) — Pizza Shop Analogy
Socho tumhari **pizza shop** hai: **10 orders** (`jobs`) aur **3 chefs** (`workers`).

- `results` slice = counter pe **10 numbered trays** (`#0` se `#9`). Har chef apna pizza sidha apne number wali tray pe rakhta hai — koi fight nahi, koi lock nahi, aur order exact sahi rehta hai.
- `idxCh` (unbuffered) = manager ek-ek karke order number **tabhi** deta hai jab koi chef free ho.
- `ctx` + `cancel()` = kitchen ka **emergency stop alarm**.
- `once.Do` + `firstErr` = agar pehle chef se galti hui ("oven kharab"), to woh **ek baar** alarm bajata hai aur board pe asli reason likh deta hai. Baad wale errors overwrite nahi karte.
- `break dispatch` = alarm bajte hi manager naye tickets dena band kar deta hai.
- `close(idxCh)` = manager bolta hai *"ab aur orders nahi hain"* taaki chefs forever wait na karein.
- `wg.Wait()` = manager tab tak shop band nahi karta jab tak **teeno chefs bahar na aa jayein**.
- `firstErr` pehle check karna = malik ko asli reason batana ("oven kharab"), sirf yeh nahi ki "alarm baj gaya tha".
