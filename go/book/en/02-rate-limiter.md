# Chapter 02 — Rate Limiter (Token Bucket)

**Goal:** Limit how many requests can run per second while allowing short bursts, staying **race-free** under concurrent callers, and **never leaking a background goroutine**.

---

## 1. The Arcade Token Jar Analogy

Imagine an arcade machine that takes **1 token** per game:

- A **jar** holds at most **`capacity` tokens** (e.g., 5 = burst size).
- Every second, **`rate` new tokens** drip into the jar (e.g., 2 tokens/sec).
- If the jar is **full**, extra tokens overflow and disappear.
- When a request arrives (`Allow()`):
  - **Token available?** Take 1 token and return `true`.
  - **Jar empty?** Return `false` immediately.
- **No background timer goroutine needed.** Calculate how many tokens *would* have dripped in since `lastRefill` on demand inside `Allow()`.

---

## 2. The 15-Line Core Version

Simple fixed-rate pacing with `time.NewTicker` (runnable copy: [`../../rate-limiter-basic/main.go`](../../rate-limiter-basic/main.go)):

```go
limiter := time.NewTicker(500 * time.Millisecond) // 2 req/sec
defer limiter.Stop()

for i := 1; i <= 5; i++ {
	<-limiter.C
	fmt.Println("request", i, "allowed at", time.Now().Format("15:04:05.000"))
}
```

- **Good for:** understanding pacing quickly.
- **Outgrown quickly:** no burst support, blocks instead of returning `false`, and forgetting `Stop()` leaks the ticker.

---

## 3. "Looks Clean, Actually Broken" (Common AI-Generated Version)

```go
type BadLimiter struct {
	tokens int
	cap    int
}

func NewBad(rate, cap int) *BadLimiter {
	l := &BadLimiter{tokens: cap, cap: cap}
	go func() {
		t := time.NewTicker(time.Second / time.Duration(rate))
		for range t.C {
			if l.tokens < l.cap {
				l.tokens++
			}
		}
	}()
	return l
}

func (l *BadLimiter) Allow() bool {
	if l.tokens > 0 {
		l.tokens--
		return true
	}
	return false
}
```

### Every bug hiding inside it

1. **Unstoppable background goroutine + ticker** → permanent leak for every limiter created (catastrophic for per-user limiters).
2. **Data race on `l.tokens`** → the ticker goroutine and callers read/write `l.tokens` with no mutex; two callers can spend the same last token.
3. **Division by zero / panic** if `rate <= 0`.
4. **Hardcoded `time.Now()` / real tickers** → tests must use `time.Sleep(...)` and turn slow or flaky.

---

## 4. The Full Interview Version (Lazy Token Bucket)

Verified code: [`../../rate-limiter/limiter.go`](../../rate-limiter/limiter.go) and tests: [`../../rate-limiter/limiter_test.go`](../../rate-limiter/limiter_test.go).

Key design choices:
- **Zero background goroutines** — compute refill on demand inside `Allow()`.
- **Guard invalid config** (`rate <= 0 || capacity <= 0`) with `ErrInvalidConfig`.
- **Protect state with `sync.Mutex`** (`defer l.mu.Unlock()`).
- **Backward-clock guard (`elapsed > 0`)** so a clock jump never subtracts tokens or rewinds `l.last`.
- **Cap at `capacity`** with `min(l.capacity, l.tokens + elapsed*l.rate)`.
- **Clock injection (`now func() time.Time`)** for instant, deterministic tests without `time.Sleep`.
- **Starting-pistol test trick:** `start := make(chan struct{})` + `close(start)` unblocks all 100 waiting goroutines at the exact same instant (closing broadcasts; sending wakes only one).
- **Production bonus:** Mention `golang.org/x/time/rate` for standard single-node Go limiters and idle-key eviction for per-user maps.

---

## 5. Basic vs. Full Interview Signal

- **Start fast (2–3 min):** Explain the token-jar rule (lazy refill, no goroutine) and write `Allow() bool` with `mu.Lock()`.
- **Senior signal:** Point out why background tickers leak in per-user limiters, inject the clock for deterministic tests, and mention `golang.org/x/time/rate` for production.
- **Avoid:** Jumping into Redis or distributed rate limiting unless the interviewer asks for it.

---

## 6. Timed TDD Pace (20 Minutes)

1. **0–2 min:** Clarify `Allow() bool` vs. blocking `Wait(ctx)`, burst (`capacity`), and invalid inputs.
2. **2–6 min:** Burst test (`capacity=3` allows 3, denies 4th) → struct + `Allow()`.
3. **6–10 min:** Refill & cap test (advance fake clock) → lazy refill math.
4. **10–14 min:** Concurrency test under `-race` (100 goroutines compete for 5 tokens) → verify `sync.Mutex`.
5. **14–18 min:** Invalid config guard + backward-clock test.
6. **18–20 min:** `go vet ./...` + discuss per-user eviction and distributed limiters.

---

## 7. Quick Glossary & Follow-Ups

| Term | Meaning |
| --- | --- |
| **Token bucket** | Tokens refill at `rate`/sec up to `capacity`, allowing controlled bursts. |
| **Lazy refill** | Computing added tokens on demand inside `Allow()` instead of running a background timer. |
| **Clock injection** | Passing a `now func() time.Time` field so tests control time without `time.Sleep`. |
| **Starting-pistol channel** | Closing an empty `chan struct{}` to wake all waiting goroutines simultaneously. |

**Interview follow-up questions:**
1. Why is lazy refill better than a background `time.Ticker` goroutine for a per-user API limiter?
2. What happens if the system clock moves **backward** (`elapsed < 0`)?
3. How would you build a blocking `Wait(ctx context.Context) error` on top of this?
4. When does a single-process mutex limiter stop working (multiple servers)?
