package ratelimiter

import (
	"errors"
	"sync"
	"time"
)

// ErrInvalidConfig is returned when rate or capacity is not positive.
// Hindi: Agar rate ya capacity 0 ya negative ho to yeh error return hota hai.
var ErrInvalidConfig = errors.New("rate and capacity must be greater than zero")

// Limiter is a thread-safe token bucket (the arcade token jar) with lazy refill.
// No background goroutine or ticker is started, so nothing can leak.
// Hindi: Yeh arcade token jar wala rate limiter hai — bina background goroutine ke (no leak).
type Limiter struct {
	mu       sync.Mutex
	rate     float64          // tokens added per second / har second kitne tokens add honge
	capacity float64          // max tokens the jar can hold (burst) / jar ki max limit
	tokens   float64          // current tokens in the jar / abhi jar me kitne tokens hain
	last     time.Time        // last time we refilled / pichhli baar kab refill kiya tha
	now      func() time.Time // injectable clock for tests / tests ke liye fake clock
}

// New creates a Limiter starting with a full jar of tokens.
// Hindi: Full token jar ke saath naya Limiter banata hai.
func New(rate, capacity float64) (*Limiter, error) {
	return newWithClock(rate, capacity, time.Now)
}

func newWithClock(rate, capacity float64, now func() time.Time) (*Limiter, error) {
	// Guard: reject zero or negative config before constructing the limiter.
	// Hindi: Galat config pehle hi reject kar do.
	if rate <= 0 || capacity <= 0 {
		return nil, ErrInvalidConfig
	}
	return &Limiter{
		rate:     rate,
		capacity: capacity,
		tokens:   capacity, // start full so initial burst is allowed / shuru me jar full
		last:     now(),
		now:      now,
	}, nil
}

// Allow reports whether one request may proceed right now (takes 1 token if available).
// Hindi: Check karta hai ki ek request abhi chal sakti hai ya nahi (token hai to 1 nikaalta hai).
func (l *Limiter) Allow() bool {
	// Lock so two goroutines can never spend the same last token (no data race).
	// Hindi: Lock lagao taaki do goroutines ek hi last token double-spend na karein.
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	elapsed := now.Sub(l.last).Seconds()

	// Only refill when time moved forward (protects against backward clock jumps).
	// Cap at capacity so idle periods can't build up an unlimited flood.
	// Hindi: Sirf time aage badhne pe refill karo aur capacity pe cap rakho taaki flood na aaye.
	if elapsed > 0 {
		l.tokens = min(l.capacity, l.tokens+elapsed*l.rate)
		l.last = now
	}

	// Token available? Take 1 and say yes; otherwise reject immediately.
	// Hindi: Token hai to 1 ghata ke true return karo, warna turant false.
	if l.tokens >= 1 {
		l.tokens--
		return true
	}
	return false
}
