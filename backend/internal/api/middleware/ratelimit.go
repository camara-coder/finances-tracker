package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/rcamara/debt-tracker/internal/httputil"
	rediscache "github.com/rcamara/debt-tracker/internal/repository/redis"
)

func RateLimit(cache *rediscache.Cache, limit int, window time.Duration, prefix string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := fmt.Sprintf("ratelimit:%s:%s", prefix, clientIP(r))

			count, err := cache.Incr(r.Context(), key, window)
			if err != nil {
				// On Redis failure, allow the request through
				next.ServeHTTP(w, r)
				return
			}

			if count > int64(limit) {
				httputil.RespondError(w, r, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Strip port
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx]
	}
	return addr
}
