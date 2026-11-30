package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alexey-y-a/highload-users-service/internal/metrics"
)

func Metrics() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			wrapped := &responseWriter{ResponseWriter: w}

			next.ServeHTTP(wrapped, r)

			status := wrapped.status
			if status == 0 {
				status = http.StatusOK
			}

			path := pathLabel(r.URL.Path)
			method := r.Method
			statusCode := strconv.Itoa(status)

			metrics.HTTPRequestsTotal.WithLabelValues(method, path, statusCode).Inc()

			metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(time.Since(start).Seconds())

			if status >= http.StatusBadRequest {
				metrics.HTTPErrorsTotal.WithLabelValues(method, path, statusCode).Inc()
			}
		})
	}
}

func pathLabel(path string) string {
	switch path {
	case "/api/users", "/api/users/export", "/healthz", "/metrics":
		return path
	}

	const userPrefix = "/api/users/"
	if strings.HasPrefix(path, userPrefix) {
		rawID := strings.TrimPrefix(path, userPrefix)

		_, err := strconv.ParseInt(rawID, 10, 64)
		if err == nil {
			return "/api/users/{id}"
		}
	}

	return "unknown"
}
