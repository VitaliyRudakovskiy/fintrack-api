package middleware

import (
	"fintrack-api/internal/platform/httpx"
	"net"
	"net/http"
	"sync"
	"time"
)

func RateLimit(limit int, window time.Duration, ipHeader string) func(http.Handler) http.Handler {
	var mu sync.Mutex
	counts := make(map[string]int)
	windowStart := time.Now()

	allow := func(ip string) bool {
		mu.Lock()
		defer mu.Unlock()

		if time.Since(windowStart) >= window {
			counts = make(map[string]int)
			windowStart = time.Now()
		}
		counts[ip]++
		return counts[ip] <= limit
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			if ipHeader != "" {
				if value := r.Header.Get(ipHeader); value != "" {
					ip = value
				}
			}

			if !allow(ip) {
				httpx.WriteError(w, http.StatusTooManyRequests, "too many requests", "too_many_requests")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
