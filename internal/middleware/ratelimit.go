package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"rate-limiter/internal/limiter"
	"rate-limiter/internal/metrics" // Import local metrics package

	"github.com/prometheus/client_golang/prometheus"
)

// RateLimitMiddleware creates a handler that enforces rate limits
func RateLimitMiddleware(l limiter.Limiter, limit int, window int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract Client ID (from IP or Header)
			clientID := r.RemoteAddr
			// Basic cleanup for IP (remove port)
			if strings.Contains(clientID, ":") {
				clientID = strings.Split(clientID, ":")[0]
			}
			// Ideally support X-Forwarded-For or API Key
			if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
				clientID = apiKey
			}

			key := fmt.Sprintf("ratelimit:%s", clientID)

			timer := prometheus.NewTimer(metrics.RequestDuration.WithLabelValues())
			defer timer.ObserveDuration()

			allowed, remaining, err := l.Allow(r.Context(), key, limit, time.Duration(window)*time.Second)
			
			// Set headers
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Duration(window)*time.Second).Unix()))

			if err != nil {
				// On Redis error, fail open or closed?
				// "Human" approach: log error and maybe fail open (allow) to avoid outage, 
				// or fail closed for strict security. Let's fail open but log it (simulated).
				fmt.Printf("Rate limiter error: %v\n", err)
				next.ServeHTTP(w, r)
				return
			}

			if !allowed {
				metrics.RequestsTotal.WithLabelValues("blocked").Inc()
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			metrics.RequestsTotal.WithLabelValues("allowed").Inc()
			next.ServeHTTP(w, r)
		})
	}
}
