package retry

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var defaultCfg = Config{
	MaxAttempts: 3,
	Strategy:    NewExponentialBackoffWithJitter(100*time.Millisecond, 5*time.Second, 2.0, 0.1),
}

func TestExecutor_Execute_Success(t *testing.T) {
	executor := NewExecutor(defaultCfg)

	callCount := 0
	err := executor.Execute(context.Background(), "test-method", func() error {
		callCount++
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

func TestExecutor_Execute_SuccessAfterRetries(t *testing.T) {
	cfg := Config{
		MaxAttempts: 3,
		Strategy:    NewExponentialBackoffWithJitter(10*time.Millisecond, 100*time.Millisecond, 2.0, 0.0),
	}
	executor := NewExecutor(cfg)

	callCount := 0
	err := executor.Execute(context.Background(), "test-method", func() error {
		callCount++
		if callCount < 3 {
			return status.Error(codes.Unavailable, "service unavailable")
		}
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, 3, callCount)
}

func TestExecutor_Execute_MaxAttemptsReached(t *testing.T) {
	cfg := Config{
		MaxAttempts: 3,
		Strategy:    NewExponentialBackoffWithJitter(10*time.Millisecond, 100*time.Millisecond, 2.0, 0.0),
	}

	executor := NewExecutor(cfg)

	callCount := 0
	err := executor.Execute(context.Background(), "test-method", func() error {
		callCount++
		return status.Error(codes.Unavailable, "service unavailable")
	})

	require.Error(t, err)
	assert.Equal(t, 3, callCount)
}

func TestExecutor_Execute_NonRetriableError(t *testing.T) {
	cfg := Config{
		MaxAttempts: 3,
		Strategy:    NewExponentialBackoffWithJitter(10*time.Millisecond, 100*time.Millisecond, 2.0, 0.0),
	}
	executor := NewExecutor(cfg)

	callCount := 0
	err := executor.Execute(context.Background(), "test-method", func() error {
		callCount++
		return status.Error(codes.NotFound, "not found")
	})

	require.Error(t, err)
	assert.Equal(t, 1, callCount)
}

func TestExecutor_Execute_ContextCanceled(t *testing.T) {
	cfg := Config{
		MaxAttempts: 5,
		Strategy:    NewExponentialBackoffWithJitter(100*time.Millisecond, 1*time.Second, 2.0, 0.0),
	}
	executor := NewExecutor(cfg)

	ctx, cancel := context.WithCancel(context.Background())

	callCount := 0
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := executor.Execute(ctx, "test-method", func() error {
		callCount++
		return status.Error(codes.Unavailable, "service unavailable")
	})

	require.ErrorIs(t, err, context.Canceled)
	assert.LessOrEqual(t, callCount, 2)
}

func TestExecuteWithResult_Success(t *testing.T) {
	executor := NewExecutor(defaultCfg)

	callCount := 0
	result, err := ExecuteWithResult(context.Background(), executor, "test-method", func() (string, error) {
		callCount++
		return "success", nil
	})

	require.NoError(t, err)
	assert.Equal(t, "success", result)
	assert.Equal(t, 1, callCount)
}

func TestExecuteWithResult_SuccessAfterRetries(t *testing.T) {
	cfg := Config{
		MaxAttempts: 3,
		Strategy:    NewExponentialBackoffWithJitter(10*time.Millisecond, 100*time.Millisecond, 2.0, 0.0),
	}
	executor := NewExecutor(cfg)

	callCount := 0
	result, err := ExecuteWithResult(context.Background(), executor, "test-method", func() (int, error) {
		callCount++
		if callCount < 2 {
			return 0, status.Error(codes.Unavailable, "service unavailable")
		}
		return 42, nil
	})

	require.NoError(t, err)
	assert.Equal(t, 42, result)
	assert.Equal(t, 2, callCount)
}

func TestExecuteWithResult_MaxAttemptsReached(t *testing.T) {
	cfg := Config{
		MaxAttempts: 3,
		Strategy:    NewExponentialBackoffWithJitter(10*time.Millisecond, 100*time.Millisecond, 2.0, 0.0),
	}
	executor := NewExecutor(cfg)

	callCount := 0
	result, err := ExecuteWithResult(context.Background(), executor, "test-method", func() (string, error) {
		callCount++
		return "", status.Error(codes.Unavailable, "service unavailable")
	})

	require.Error(t, err)
	assert.Equal(t, "", result)
	assert.Equal(t, 3, callCount)
}

func TestExecutor_CalculateDelay(t *testing.T) {
	cfg := Config{
		MaxAttempts: 5,
		Strategy:    NewExponentialBackoffWithJitter(100*time.Millisecond, 2*time.Second, 2.0, 0.0),
	}

	delay1 := cfg.Strategy.NextDelay(1)
	assert.Equal(t, 100*time.Millisecond, delay1)

	delay2 := cfg.Strategy.NextDelay(2)
	assert.Equal(t, 200*time.Millisecond, delay2)

	delay3 := cfg.Strategy.NextDelay(3)
	assert.Equal(t, 400*time.Millisecond, delay3)

	delay4 := cfg.Strategy.NextDelay(4)
	assert.Equal(t, 800*time.Millisecond, delay4)

	delay5 := cfg.Strategy.NextDelay(5)
	assert.Equal(t, 1600*time.Millisecond, delay5)
}

func TestExecutor_CalculateDelay_MaxCap(t *testing.T) {
	cfg := Config{
		MaxAttempts: 10,
		Strategy:    NewExponentialBackoffWithJitter(100*time.Millisecond, 500*time.Millisecond, 2.0, 0.0),
	}

	delay := cfg.Strategy.NextDelay(5)
	assert.Equal(t, 500*time.Millisecond, delay)
}

func TestExecutor_CalculateDelay_WithJitter(t *testing.T) {
	cfg := Config{
		MaxAttempts: 5,
		Strategy:    NewExponentialBackoffWithJitter(100*time.Millisecond, 2*time.Second, 2.0, 0.2),
	}

	delays := make(map[time.Duration]bool)
	for i := 0; i < 10; i++ {
		delay := cfg.Strategy.NextDelay(1)
		delays[delay] = true
		assert.GreaterOrEqual(t, delay, 80*time.Millisecond)
		assert.LessOrEqual(t, delay, 120*time.Millisecond)
	}

	assert.Greater(t, len(delays), 1)
}

func TestShouldRetry_GRPCCodes(t *testing.T) {
	executor := NewExecutor(defaultCfg)

	tests := []struct {
		name        string
		code        codes.Code
		shouldRetry bool
	}{
		{"ResourceExhausted", codes.ResourceExhausted, true},
		{"Unavailable", codes.Unavailable, true},
		{"DeadlineExceeded", codes.DeadlineExceeded, true},
		{"Aborted", codes.Aborted, true},
		{"Internal", codes.Internal, true},
		{"NotFound", codes.NotFound, false},
		{"InvalidArgument", codes.InvalidArgument, false},
		{"PermissionDenied", codes.PermissionDenied, false},
		{"Unauthenticated", codes.Unauthenticated, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := status.Error(tt.code, "test error")
			result := executor.shouldRetry(err)
			assert.Equal(t, tt.shouldRetry, result)
		})
	}
}

func TestShouldRetry_ContextErrors(t *testing.T) {
	executor := NewExecutor(defaultCfg)

	assert.False(t, executor.shouldRetry(context.Canceled))
	assert.False(t, executor.shouldRetry(context.DeadlineExceeded))
}

func TestShouldRetry_NilError(t *testing.T) {
	executor := NewExecutor(defaultCfg)
	assert.False(t, executor.shouldRetry(nil))
}

func TestHTTPError(t *testing.T) {
	err := httpError{429, "Too Many Requests"}
	assert.Equal(t, "Too Many Requests", err.Error())
	assert.Equal(t, 429, err.code)
}
