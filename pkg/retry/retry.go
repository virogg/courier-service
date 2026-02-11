package retry

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrMaxAttemptsExceeded = errors.New("max retry attempts exceeded")

var (
	gatewayRetriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_retries_total",
			Help: "Total number of gateway retries",
		},
		[]string{"service", "method"},
	)
)

type Strategy interface {
	NextDelay(attempt int) time.Duration
}

type Config struct {
	MaxAttempts int
	Strategy    Strategy
}

type Executor struct {
	cfg         Config
	serviceName string
}

func NewExecutor(config Config) *Executor {
	if config.MaxAttempts == 0 {
		config.MaxAttempts = 5
	}
	if config.Strategy == nil {
		config.Strategy = NewExponentialBackoffWithJitter(100*time.Millisecond, 5*time.Second, 2.0, 0.1)
	}
	return &Executor{cfg: config}
}

func (r *Executor) Execute(ctx context.Context, methodName string, fn func() error) error {
	var lastErr error

	for attempt := 1; attempt <= r.cfg.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		if !r.shouldRetry(err) {
			return err
		}

		if attempt == r.cfg.MaxAttempts {
			break
		}

		gatewayRetriesTotal.WithLabelValues(r.serviceName, methodName).Inc()

		delay := r.cfg.Strategy.NextDelay(attempt)

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return fmt.Errorf("%w: %v", ErrMaxAttemptsExceeded, lastErr)
}

func (r *Executor) shouldRetry(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// grpc
	if s, ok := status.FromError(err); ok {
		switch s.Code() {
		case codes.ResourceExhausted, // 429
			codes.Unavailable, // 503
			codes.DeadlineExceeded,
			codes.Aborted,
			codes.Internal:
			return true
		default:
			return false
		}
	}

	// http
	var httpErr *httpError
	if errors.As(err, &httpErr) {
		switch httpErr.code {
		case http.StatusTooManyRequests,
			http.StatusInternalServerError,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout:
			return true
		default:
			return false
		}
	}

	return false
}

type httpError struct {
	code int
	msg  string
}

func (e *httpError) Error() string {
	return e.msg
}

func ExecuteWithResult[T any](ctx context.Context, e *Executor, methodName string, fn func() (T, error)) (T, error) {
	var res T
	var lastErr error

	for attempt := 1; attempt <= e.cfg.MaxAttempts; attempt++ {
		r, err := fn()
		if err == nil {
			return r, nil
		}

		lastErr = err

		if !e.shouldRetry(err) {
			return res, err
		}

		if attempt == e.cfg.MaxAttempts {
			break
		}

		gatewayRetriesTotal.WithLabelValues(e.serviceName, methodName).Inc()

		delay := e.cfg.Strategy.NextDelay(attempt)

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return res, ctx.Err()
		}
	}

	return res, lastErr
}

type ExponentialBackoffWithJitter struct {
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	JitterFactor float64
}

func NewExponentialBackoffWithJitter(initial, max time.Duration, multiplier, jitter float64) *ExponentialBackoffWithJitter {
	return &ExponentialBackoffWithJitter{
		InitialDelay: initial,
		MaxDelay:     max,
		Multiplier:   multiplier,
		JitterFactor: jitter,
	}
}

func (e *ExponentialBackoffWithJitter) NextDelay(attempt int) time.Duration {
	delay := float64(e.InitialDelay) * math.Pow(e.Multiplier, float64(attempt-1))
	if delay > float64(e.MaxDelay) {
		delay = float64(e.MaxDelay)
	}

	jitter := delay * e.JitterFactor * (rand.Float64()*2 - 1)
	delay += jitter

	if delay < 0 {
		delay = 0
	}

	return time.Duration(delay)
}

type FixedDelay struct {
	Delay time.Duration
}

func NewFixedDelay(delay time.Duration) *FixedDelay {
	return &FixedDelay{Delay: delay}
}

func (f *FixedDelay) NextDelay(attempt int) time.Duration {
	return f.Delay
}
