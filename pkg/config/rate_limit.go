package config

import "time"

type RateLimitConfig struct {
	Rate       int
	BucketSize int
	CleanupAge time.Duration
}
