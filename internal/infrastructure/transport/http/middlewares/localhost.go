package middlewares

import (
	"net/http"
	"strings"

	"service-courier/pkg/logger"
)

func Localhoster(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			remoteIP := r.RemoteAddr
			if colonIdx := strings.LastIndex(remoteIP, ":"); colonIdx != -1 {
				remoteIP = remoteIP[:colonIdx]
			}

			if remoteIP != "127.0.0.1" && remoteIP != "::1" && remoteIP != "localhost" {
				log.Warn("Blocked access from non-localhost",
					logger.NewField("remote_ip", remoteIP),
					logger.NewField("path", r.URL.Path),
				)
				http.Error(w, "Forbidden: access is restricted to localhost", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
