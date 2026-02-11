package config

import (
	"strings"
	"time"

	"service-courier/pkg/retry"
)

type RetryConfig struct {
	MaxAttempts  int
	baseDelay    time.Duration
	maxDelay     time.Duration
	strategyName string
}

func (c *RetryConfig) GetStrategy() retry.Strategy {
	switch strings.ToLower(c.strategyName) {
	case "fixed":
		return retry.NewFixedDelay(c.baseDelay)
	case "exponential":
		fallthrough
	default:
		return retry.NewExponentialBackoffWithJitter(c.baseDelay, c.maxDelay, 2.0, 0.1)
	}
}
