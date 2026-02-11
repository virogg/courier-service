package ratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTokenBucket_Allow(t *testing.T) {
	tb := NewTokenBucket(10, 5)

	for range 10 {
		assert.True(t, tb.Allow())
	}
	assert.False(t, tb.Allow())
}

func TestTokenBucket_Refill_RespectsCapacity(t *testing.T) {
	tb := NewTokenBucket(10, 5)

	cnt := 0
	for range 15 {
		if tb.Allow() {
			cnt++
		}
	}

	assert.Equal(t, 10, cnt)
}

func TestTokenBucket_ConcurrentAccess(t *testing.T) {
	tb := NewTokenBucket(100, 50)

	var wg sync.WaitGroup
	var cnt atomic.Int32

	for range 100 {
		wg.Go(func() {
			if tb.Allow() {
				cnt.Add(1)
			}
		})
	}
	wg.Wait()

	assert.Equal(t, cnt.Load(), int32(100))
}

func TestTokenBucket_ContinuousRefill(t *testing.T) {
	tb := NewTokenBucket(5, 2)

	cnt1 := 0
	for range 5 {
		if tb.Allow() {
			cnt1++
		}
	}

	assert.Equal(t, 5, cnt1)

	time.Sleep(1*time.Second + 100*time.Millisecond)

	cnt2 := 0
	for range 5 {
		if tb.Allow() {
			cnt2++
		}
	}

	assert.Equal(t, 2, cnt2)
}

func TestTokenBucket_ZeroCapacity(t *testing.T) {
	tb := NewTokenBucket(0, 5)

	assert.False(t, tb.Allow())
}

func TestTokenBucket_HighFrequencyRequests(t *testing.T) {
	tb := NewTokenBucket(10, 5)

	results := make([]bool, 15)
	for i := range 15 {
		results[i] = tb.Allow()
	}

	cnt := 0
	for _, result := range results {
		if result {
			cnt++
		}
	}

	assert.GreaterOrEqual(t, cnt, 10)
}
