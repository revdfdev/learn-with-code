# Rate Limiter — Study Notes (English + Roman Hindi)

Companion notes for [`limiter.go`](limiter.go) and [`limiter_test.go`](limiter_test.go). Chapter version: [`../book/02-rate-limiter.md`](../book/02-rate-limiter.md).

## Key points
- **Lazy refill (no background goroutine):** compute added tokens inside `Allow()` using `elapsed := now.Sub(l.last).Seconds()`. Zero leaks even with millions of per-user limiters.
- **Backward clock guard (`elapsed > 0`):** ignores negative elapsed durations so a clock jump never subtracts existing tokens or rewinds `l.last`.
- **Cap at `capacity`:** `min(l.capacity, l.tokens + elapsed*l.rate)` prevents idle periods from turning into a flood.
- **Clock injection (`now func() time.Time`):** makes tests instant and deterministic without `time.Sleep`.
- **Starting-pistol pattern:** `start := make(chan struct{})` + `close(start)` unblocks **all** waiting goroutines at once (broadcast), whereas sending a value wakes only one receiver.
- **Production note:** use `golang.org/x/time/rate` for standard single-node Go token buckets.

### Hindi (Roman)
- **Lazy refill:** Background ticker goroutine mat banao — `Allow()` ke andar hi time difference se tokens calculate karo (no leak).
- **Backward clock guard:** `elapsed > 0` check karo taaki clock peeche jane pe existing tokens na katein.
- **Capacity cap:** `min(l.capacity, ...)` se idle time ke baad sudden flood rukta hai.
- **Clock injection:** `now func() time.Time` pass karne se tests me `time.Sleep` ki zarurat nahi padti.
- **Starting pistol (`close(start)`):** Channel close karne se saari waiting goroutines **ek saath** chhoot-ti hain (broadcast), jabki value send karne se sirf ek ko milti hai.
- **Production:** Real apps me `golang.org/x/time/rate` use kar sakte ho.
