package ratelimiter

import (
	"sync"
	"time"
)

type IPLimiter struct {
	mu sync.Mutex

	limiters   map[string]*TokenBucket
	refillRate int
	size       int
	cleanupAge time.Duration
}

func NewIPLimiter(refillRate, size int, cleanupAge time.Duration) *IPLimiter {
	lim := &IPLimiter{
		limiters:   make(map[string]*TokenBucket),
		refillRate: refillRate,
		size:       size,
		cleanupAge: cleanupAge,
	}

	go lim.cleanupLoop()

	return lim
}

func (ipl *IPLimiter) Allow(ip string) bool {
	ipl.mu.Lock()
	limiter, ok := ipl.limiters[ip]
	if !ok {
		limiter = NewTokenBucket(ipl.size, ipl.refillRate)
		ipl.limiters[ip] = limiter
	}
	ipl.mu.Unlock()

	return limiter.Allow()
}

func (ipl *IPLimiter) cleanupLoop() {
	ticker := time.NewTicker(ipl.cleanupAge)
	defer ticker.Stop()

	for range ticker.C {
		ipl.cleanup()
	}
}

func (ipl *IPLimiter) cleanup() {
	ipl.mu.Lock()
	defer ipl.mu.Unlock()

	cutoff := time.Now().Add(-ipl.cleanupAge)

	ipsToDelete := make([]string, 0)
	for ip, limiter := range ipl.limiters {
		limiter.mu.Lock()
		if limiter.lastRefill.Before(cutoff) {
			ipsToDelete = append(ipsToDelete, ip)
		}
		limiter.mu.Unlock()
	}

	for _, ip := range ipsToDelete {
		delete(ipl.limiters, ip)
	}
}
