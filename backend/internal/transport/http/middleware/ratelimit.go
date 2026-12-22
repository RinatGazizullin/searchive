package middleware

import (
	"encoding/json"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const defaultRateLimitEntryTTL = 10 * time.Minute

type KeyFunc func(r *http.Request) string

type RateLimiterConfig struct {
	Rate     float64
	Burst    int
	EntryTTL time.Duration
	KeyFunc  KeyFunc
	Now      func() time.Time
}

type tokenBucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

type TokenBucketLimiter struct {
	mu          sync.Mutex
	rate        float64
	burst       float64
	entryTTL    time.Duration
	keyFunc     KeyFunc
	now         func() time.Time
	buckets     map[string]*tokenBucket
	lastCleanup time.Time
}

func NewTokenBucketLimiter(cfg RateLimiterConfig) *TokenBucketLimiter {
	rate := cfg.Rate
	if rate <= 0 {
		rate = 1
	}
	burst := cfg.Burst
	if burst <= 0 {
		burst = 1
	}
	entryTTL := cfg.EntryTTL
	if entryTTL <= 0 {
		entryTTL = defaultRateLimitEntryTTL
	}
	keyFunc := cfg.KeyFunc
	if keyFunc == nil {
		keyFunc = KeyByUserOrIP
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	return &TokenBucketLimiter{
		rate:        rate,
		burst:       float64(burst),
		entryTTL:    entryTTL,
		keyFunc:     keyFunc,
		now:         nowFn,
		buckets:     make(map[string]*tokenBucket),
		lastCleanup: nowFn(),
	}
}

func (l *TokenBucketLimiter) Allow(key string) (bool, time.Duration) {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.entryTTL {
		l.pruneLocked(now)
		l.lastCleanup = now
	}

	b, ok := l.buckets[key]
	if !ok {
		b = &tokenBucket{
			tokens:     l.burst,
			lastRefill: now,
			lastSeen:   now,
		}
		l.buckets[key] = b
	} else {
		elapsed := now.Sub(b.lastRefill).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
			b.lastRefill = now
		}
		b.lastSeen = now
	}

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true, 0
	}

	deficit := 1.0 - b.tokens
	retryAfter := time.Duration(math.Ceil((deficit / l.rate) * float64(time.Second)))
	if retryAfter < time.Second {
		retryAfter = time.Second
	}
	return false, retryAfter
}

func (l *TokenBucketLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := l.keyFunc(r)
		allowed, retryAfter := l.Allow(key)
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{
					"code":    "RATE_LIMITED",
					"message": shared.ErrRateLimited.Error(),
				},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *TokenBucketLimiter) pruneLocked(now time.Time) {
	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) >= l.entryTTL {
			delete(l.buckets, key)
		}
	}
}

func KeyByUserOrIP(r *http.Request) string {
	actor := shared.ActorFromContext(r.Context())
	if actor.Authenticated && actor.UserID > 0 {
		return "user:" + strconv.FormatInt(actor.UserID, 10)
	}
	return KeyByIP(r)
}

func KeyByIP(r *http.Request) string {
	return "ip:" + extractClientIP(r)
}

func extractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first := strings.TrimSpace(strings.Split(xff, ",")[0])
		if first != "" {
			return first
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
