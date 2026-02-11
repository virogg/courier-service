package middlewares

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	rip "github.com/vikram1565/request-ip"

	"service-courier/pkg/logger"
	limiter "service-courier/pkg/ratelimiter"
)

var (
	rateLimitExceededTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rate_limit_exceeded_total",
			Help: "Total number of rate limit excesses",
		},
		[]string{"ip", "path", "method"},
	)
)

func GlobalRateLimiter(limiter *limiter.TokenBucket, log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				log.Warn("rate limit exceeded",
					logger.NewField("path", r.URL.Path),
					logger.NewField("method", r.Method),
				)

				rateLimitExceededTotal.WithLabelValues("global", r.URL.Path, r.Method).Inc()

				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func IPRateLimiter(limiter *limiter.IPLimiter, log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := rip.GetClientIP(r)

			if !limiter.Allow(ip) {
				log.Warn("rate limit exceeded",
					logger.NewField("ip", ip),
					logger.NewField("path", r.URL.Path),
					logger.NewField("method", r.Method),
				)

				rateLimitExceededTotal.WithLabelValues(ip, r.URL.Path, r.Method).Inc()

				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
