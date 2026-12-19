# Chapter 02 — Rate Limiter (Token Bucket)

**Goal:** Ek second me kitni requests chal sakti hain use limit karo, chhota burst allow karo, multiple goroutines ke beech **race-free** rakho, aur **koi background goroutine leak mat hone do**.

---

## 1. Arcade Token Jar Analogy

Socho ek arcade game machine hai jo **1 token** daalne pe chalti hai:

- Ek **jar** hai jisme max **`capacity` tokens** aa sakte hain (jaise 5 = burst limit).
- Har second **`rate` naye tokens** jar me girti hain (jaise 2 tokens/sec).
- Jar **full** ho to extra tokens overflow hoke gir jate hain.
- Jab request aaye (`Allow()`):
  - **Token hai?** 1 token nikaal ke `true` return karo.
  - **Jar khaali hai?** Turant `false` return karo.
- **Background timer goroutine ki zarurat nahi!** `Allow()` call hone par hi calculate kar lo ki `lastRefill` se ab tak kitne tokens aaye honge.

---

## 2. 15-Line Core Version

Simple fixed-rate pacing `time.NewTicker` ke saath (runnable copy: [`../../rate-limiter-basic/main.go`](../../rate-limiter-basic/main.go)):

```go
limiter := time.NewTicker(500 * time.Millisecond) // 2 req/sec
defer limiter.Stop()

for i := 1; i <= 5; i++ {
	<-limiter.C
	fmt.Println("request", i, "allowed at", time.Now().Format("15:04:05.000"))
}
```

- **Achha hai:** pacing jaldi samajh aa jati hai.
- **Limit:** burst nahi hai, `false` ki jagah block karta hai, aur `Stop()` bhool jao to leak hota hai.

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

### Iske andar chhupe 4 bugs

1. **Kabhi na rukne wali background goroutine + ticker** → har naye limiter pe leak (per-user limiters me disaster).
2. **`l.tokens` pe data race** → ticker goroutine aur callers bina mutex ke read/write karte hain; do callers ek hi last token spend kar sakte hain.
3. **`rate <= 0` pe divide-by-zero / panic.**
4. **Real `time.Now()` / ticker** → tests ko `time.Sleep(...)` karna padta hai (slow aur flaky).

---

## 4. Full Interview Version (Lazy Token Bucket)

Verified code: [`../../rate-limiter/limiter.go`](../../rate-limiter/limiter.go) aur tests: [`../../rate-limiter/limiter_test.go`](../../rate-limiter/limiter_test.go).

Main decisions:
- **Zero background goroutines** — `Allow()` ke andar hi on-demand refill calculate karo.
- **Invalid config guard** (`rate <= 0 || capacity <= 0`) → `ErrInvalidConfig`.
- **`sync.Mutex` protection** (`defer l.mu.Unlock()`).
- **Backward-clock guard (`elapsed > 0`)** taaki clock peeche jane pe existing tokens na katein.
- **`capacity` pe cap** (`min(l.capacity, l.tokens + elapsed*l.rate)`).
- **Clock injection (`now func() time.Time`)** — bina `time.Sleep` ke instant, deterministic tests.
- **Starting-pistol test trick:** `start := make(chan struct{})` + `close(start)` se 100 goroutines **ek hi instant** pe `Allow()` call karti hain (close sabko broadcast wake karta hai).
- **Production bonus:** Single-node Go ke liye `golang.org/x/time/rate` aur per-user map me idle-key eviction mention karo.

---

## 5. Basic vs. Full Interview Signal

- **Fast start (2–3 min):** Token jar rule (lazy refill, no goroutine) bolke `Allow() bool` + `mu.Lock()` likh do.
- **Senior signal:** Per-user limiter me ticker leak kyun hota hai, clock injection, aur `golang.org/x/time/rate`.
- **Avoid:** Interviewer ke bina puche Redis / distributed limiter me mat ghuso.

---

## 6. Timed TDD Pace (20 Minutes)

1. **0–2 min:** `Allow() bool` vs blocking `Wait(ctx)`, burst (`capacity`), invalid inputs clear karo.
2. **2–6 min:** Burst test (`capacity=3` → 3 `true`, 4th `false`) → struct + `Allow()`.
3. **6–10 min:** Refill aur cap test (fake clock aage badhao) → lazy refill math.
4. **10–14 min:** Concurrency test `-race` ke saath (100 goroutines, 5 tokens) → `sync.Mutex` verify karo.
5. **14–18 min:** Invalid config guard + backward clock test.
6. **18–20 min:** `go vet ./...` + per-user eviction aur distributed limiters discuss karo.

---

## 7. Quick Glossary & Follow-Ups

| Term | Roman Hindi |
| --- | --- |
| **Token bucket** | `rate`/sec ke hisaab se tokens add hote hain, max `capacity` tak (burst allow). |
| **Lazy refill** | Background timer ke bajay `Allow()` call pe time diff se tokens calculate karna. |
| **Clock injection** | Test me `time.Sleep` se bachne ke liye fake `now func() time.Time` pass karna. |
| **Starting-pistol channel** | Empty `chan struct{}` ko close karke saari waiting goroutines ko ek saath jagana. |

**Interview follow-up questions:**
1. Per-user API limiter me background `time.Ticker` goroutine se lazy refill kyun better hai?
2. System clock **peeche** chali jaye (`elapsed < 0`) to kya bug aa sakta hai?
3. Iske upar blocking `Wait(ctx context.Context) error` kaise banaoge?
4. Multiple servers hone par single-process mutex limiter kyun kaam nahi karta?
