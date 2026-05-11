package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

type bucket struct {
	tokens     float64
	maxTokens  float64
	refillRate float64 // tokens per second
	lastRefill time.Time
	mu         sync.Mutex
}

func (b *bucket) allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.lastRefill = now

	// Refill tokens based on elapsed time
	b.tokens += elapsed * b.refillRate
	if b.tokens > b.maxTokens {
		b.tokens = b.maxTokens
	}

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

type RateLimitMiddleware struct {
	buckets    sync.Map
	maxTokens  float64
	refillRate float64
}

// maxRequests = max burst, refillRate = requests per second
func NewRateLimit(maxRequests int, refillRate float64) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		maxTokens:  float64(maxRequests),
		refillRate: refillRate,
	}
}

func (rl *RateLimitMiddleware) getBucket(key string) *bucket {
	val, ok := rl.buckets.Load(key)
	if !ok {
		b := &bucket{
			tokens:     rl.maxTokens,
			maxTokens:  rl.maxTokens,
			refillRate: rl.refillRate,
			lastRefill: time.Now(),
		}
		rl.buckets.Store(key, b)
		return b
	}
	return val.(*bucket)
}

func (rl *RateLimitMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Rate limit per API key
		apiKey := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")

		b := rl.getBucket(apiKey)
		if !b.allow() {
			writeJSON(w, http.StatusTooManyRequests, "rate limit exceeded, slow down")
			return
		}

		next.ServeHTTP(w, r)
	})
}