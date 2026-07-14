package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"tradieconnect/backend/internal/common/response"
)

type rateLimitBucket string

const (
	rateLimitBucketDefault rateLimitBucket = "default"
	rateLimitBucketAuth    rateLimitBucket = "auth"
	rateLimitBucketWrite   rateLimitBucket = "write"
	rateLimitBucketAdmin   rateLimitBucket = "admin"
)

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

// RateLimitConfig contains request-per-window limits per endpoint class.
type RateLimitConfig struct {
	Enabled      bool
	Window       time.Duration
	DefaultLimit int
	AuthLimit    int
	WriteLimit   int
	AdminLimit   int
}

type inMemoryRateLimiter struct {
	mu          sync.Mutex
	entries     map[string]rateLimitEntry
	window      time.Duration
	lastCleanup time.Time
}

func newInMemoryRateLimiter(window time.Duration) *inMemoryRateLimiter {
	return &inMemoryRateLimiter{
		entries: make(map[string]rateLimitEntry),
		window:  window,
	}
}

func (l *inMemoryRateLimiter) allow(key string, limit int, now time.Time) (bool, time.Duration) {
	if limit <= 0 {
		return true, 0
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lastCleanup.IsZero() || now.Sub(l.lastCleanup) >= l.window {
		l.cleanup(now)
		l.lastCleanup = now
	}

	entry, ok := l.entries[key]
	if !ok || now.After(entry.resetAt) {
		l.entries[key] = rateLimitEntry{
			count:   1,
			resetAt: now.Add(l.window),
		}
		return true, 0
	}

	entry.count++
	l.entries[key] = entry
	if entry.count > limit {
		return false, time.Until(entry.resetAt)
	}

	return true, 0
}

func (l *inMemoryRateLimiter) cleanup(now time.Time) {
	for key, entry := range l.entries {
		if now.After(entry.resetAt) {
			delete(l.entries, key)
		}
	}
}

// RateLimit throttles abusive request patterns using a lightweight in-memory limiter.
func RateLimit(cfg RateLimitConfig) Middleware {
	if !cfg.Enabled {
		return func(next http.Handler) http.Handler {
			return next
		}
	}

	if cfg.Window <= 0 {
		cfg.Window = time.Minute
	}

	limiter := newInMemoryRateLimiter(cfg.Window)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			bucket := rateLimitBucketForRequest(r)
			limit := resolveRateLimitForBucket(cfg, bucket)
			client := requestClientKey(r)
			key := string(bucket) + ":" + client

			allowed, retryAfter := limiter.allow(key, limit, time.Now())
			if !allowed {
				seconds := int(retryAfter.Seconds())
				if seconds < 1 {
					seconds = 1
				}

				w.Header().Set("Retry-After", strconv.Itoa(seconds))
				response.Error(w, http.StatusTooManyRequests, "rate limit exceeded", []response.ErrorItem{{
					Code:    "RATE_LIMITED",
					Message: "Too many requests. Please retry later.",
				}})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func resolveRateLimitForBucket(cfg RateLimitConfig, bucket rateLimitBucket) int {
	switch bucket {
	case rateLimitBucketAuth:
		if cfg.AuthLimit > 0 {
			return cfg.AuthLimit
		}
	case rateLimitBucketWrite:
		if cfg.WriteLimit > 0 {
			return cfg.WriteLimit
		}
	case rateLimitBucketAdmin:
		if cfg.AdminLimit > 0 {
			return cfg.AdminLimit
		}
	}

	return cfg.DefaultLimit
}

func rateLimitBucketForRequest(r *http.Request) rateLimitBucket {
	path := r.URL.Path

	switch {
	case strings.HasPrefix(path, "/api/v1/auth/"):
		return rateLimitBucketAuth
	case strings.HasPrefix(path, "/api/v1/admin/"):
		return rateLimitBucketAdmin
	case r.Method == http.MethodPost, r.Method == http.MethodPut, r.Method == http.MethodDelete, r.Method == http.MethodPatch:
		return rateLimitBucketWrite
	default:
		return rateLimitBucketDefault
	}
}

func requestClientKey(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		first, _, _ := strings.Cut(forwarded, ",")
		if value := strings.TrimSpace(first); value != "" {
			return value
		}
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}

	if trimmed := strings.TrimSpace(r.RemoteAddr); trimmed != "" {
		return trimmed
	}

	return "unknown"
}
