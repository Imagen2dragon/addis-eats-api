package main

import (
	"context"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type clientBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimiterStore struct {
	mu      sync.Mutex
	buckets map[string]*clientBucket
	r       rate.Limit
	burst   int
}

func newRateLimiterStore(ctx context.Context, r rate.Limit, burst int) *rateLimiterStore {
	s := &rateLimiterStore{
		buckets: make(map[string]*clientBucket),
		r:       r,
		burst:   burst,
	}

	go s.cleanupLoop(ctx)
	return s
}

func (s *rateLimiterStore) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			s.evictStale(now, 3*time.Minute)
		}
	}
}

func (s *rateLimiterStore) evictStale(now time.Time, maxAge time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for k, b := range s.buckets {
		if now.Sub(b.lastSeen) > maxAge {
			delete(s.buckets, k)
		}
	}
}

func (s *rateLimiterStore) allow(key string) (allowed bool, limit, remaining, retryAfter int) {
	now := time.Now()

	s.mu.Lock()
	b, ok := s.buckets[key]
	if !ok {
		b = &clientBucket{limiter: rate.NewLimiter(s.r, s.burst)}
		s.buckets[key] = b
	}
	b.lastSeen = now
	lim := b.limiter
	s.mu.Unlock()

	res := lim.ReserveN(now, 1)
	if !res.OK() {
		return false, s.burst, 0, 1
	}
	if delay := res.DelayFrom(now); delay > 0 {
		res.CancelAt(now)
		waitSec := max(1, int(math.Ceil(delay.Seconds())))
		return false, s.burst, 0, waitSec
	}

	rem := max(0, int(lim.Tokens()))
	return true, s.burst, rem, 0
}

// clientIP derives the peer network address strictly from RemoteAddr.
// Untrusted forwarding headers (e.g., X-Forwarded-For) are never used so attackers cannot spoof quotas.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return "unknown"
}

func (app *application) enforceLimit(store *rateLimiterStore, keyFn func(*http.Request) string) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !app.config.rateLimitEnabled || store == nil {
				next.ServeHTTP(w, r)
				return
			}

			key := keyFn(r)
			allowed, limit, remaining, retryAfter := store.allow(key)
			if !allowed {
				app.rateLimitExceeded(w, r, key, limit, retryAfter)
				return
			}

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			next.ServeHTTP(w, r)
		})
	}
}

func (app *application) rateLimit(next http.Handler) http.Handler {
	return app.enforceLimit(app.apiLimiter, func(r *http.Request) string {
		if claims, ok := claimsFrom(r); ok {
			return "user:" + claims.Sub
		}
		return "ip:" + clientIP(r)
	})(next)
}

func (app *application) rateLimitLogin(next http.Handler) http.Handler {
	return app.enforceLimit(app.loginLimiter, func(r *http.Request) string {
		return "login:" + clientIP(r)
	})(next)
}
