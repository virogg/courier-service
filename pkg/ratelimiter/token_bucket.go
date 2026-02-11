package ratelimiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	mu sync.Mutex

	cap        int
	len        int
	refillRate int
	lastRefill time.Time
}

func NewTokenBucket(cap, refillRate int) *TokenBucket {
	return &TokenBucket{
		cap:        cap,
		len:        cap,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()

	if tb.len > 0 {
		tb.len--
		return true
	}

	return false
}

func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	elapsedSec := elapsed.Nanoseconds() / int64(time.Second)

	tokensToAdd := int(elapsedSec) * tb.refillRate
	if tokensToAdd > 0 {
		tb.len += tokensToAdd
		if tb.len > tb.cap {
			tb.len = tb.cap
		}
		tb.lastRefill = now
	}
}
