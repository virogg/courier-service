package ratelimiter

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIPLimiter_Allow_SeparateLimitsPerIP(t *testing.T) {
	ipLimiter := NewIPLimiter(10, 3, 5*time.Minute)

	// ip1
	assert.True(t, ipLimiter.Allow("192.168.1.1"))
	assert.True(t, ipLimiter.Allow("192.168.1.1"))
	assert.True(t, ipLimiter.Allow("192.168.1.1"))

	// ip2
	assert.True(t, ipLimiter.Allow("192.168.1.2"))
	assert.True(t, ipLimiter.Allow("192.168.1.2"))
}

func TestIPLimiter_Allow_DeniesWhenBucketEmpty(t *testing.T) {
	ipLimiter := NewIPLimiter(0, 2, 5*time.Minute)
	ip := "192.168.1.1"

	assert.True(t, ipLimiter.Allow(ip))
	assert.True(t, ipLimiter.Allow(ip))
	assert.False(t, ipLimiter.Allow(ip))
}

func TestIPLimiter_Allow_RefillsAfterOneSecond(t *testing.T) {
	ipLimiter := NewIPLimiter(1, 1, 5*time.Minute)
	ip := "192.168.1.1"

	assert.True(t, ipLimiter.Allow(ip))
	assert.False(t, ipLimiter.Allow(ip))

	time.Sleep(1100 * time.Millisecond)

	assert.True(t, ipLimiter.Allow(ip))
	assert.False(t, ipLimiter.Allow(ip))
}

func TestIPLimiter_ConcurrentAccess(t *testing.T) {
	ipLimiter := NewIPLimiter(100, 50, 5*time.Minute)

	var wg sync.WaitGroup
	ips := []string{
		"1.2.3.1",
		"1.2.3.2",
		"1.2.3.3",
	}

	results := make(chan bool, 300)

	for range 100 {
		for _, ip := range ips {
			wg.Add(1)
			go func(ip string) {
				defer wg.Done()
				results <- ipLimiter.Allow(ip)
			}(ip)
		}
	}

	wg.Wait()
	close(results)

	allowed := 0
	for r := range results {
		if r {
			allowed++
		}
	}

	assert.Greater(t, allowed, 0)
	assert.LessOrEqual(t, allowed, len(ips)*50)
}

func TestIPLimiter_CreatesBucketOnFirstRequest(t *testing.T) {
	ipLimiter := NewIPLimiter(10, 10, 5*time.Minute)

	ipLimiter.mu.Lock()
	assert.Equal(t, 0, len(ipLimiter.limiters))
	ipLimiter.mu.Unlock()

	ipLimiter.Allow("1.2.3.1")

	ipLimiter.mu.Lock()
	assert.Equal(t, 1, len(ipLimiter.limiters))
	_, exists := ipLimiter.limiters["1.2.3.1"]
	ipLimiter.mu.Unlock()

	assert.True(t, exists)
}

func TestIPLimiter_Cleanup_RemovesInactiveBuckets(t *testing.T) {
	ipLimiter := &IPLimiter{
		limiters:   make(map[string]*TokenBucket),
		refillRate: 1,
		size:       1,
		cleanupAge: 50 * time.Millisecond,
	}

	ipLimiter.Allow("1.2.3.1")
	ipLimiter.Allow("1.2.3.2")

	ipLimiter.mu.Lock()
	assert.Equal(t, 2, len(ipLimiter.limiters))
	ipLimiter.mu.Unlock()

	time.Sleep(100 * time.Millisecond)

	ipLimiter.cleanup()

	ipLimiter.mu.Lock()
	assert.Equal(t, 0, len(ipLimiter.limiters))
	ipLimiter.mu.Unlock()
}

func TestNewIPLimiter(t *testing.T) {
	ipLimiter := NewIPLimiter(10, 20, 5*time.Minute)

	assert.Equal(t, 10, ipLimiter.refillRate)
	assert.Equal(t, 20, ipLimiter.size)
	assert.Equal(t, 5*time.Minute, ipLimiter.cleanupAge)
	assert.NotNil(t, ipLimiter.limiters)
}
