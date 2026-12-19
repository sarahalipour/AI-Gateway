package middleware

import (
	"net/http"
	"sync"
	"time"
)

type ClientLimiter struct {
	tokens     float64
	lastRefill time.Time
}

type RateLimiter struct {
	mu         sync.Mutex
	clients    map[string]*ClientLimiter
	capacity   float64
	refillRate float64
}

func NewRateLimiter(capacity float64, refillRate float64) *RateLimiter {
	return &RateLimiter{
		clients:    make(map[string]*ClientLimiter),
		capacity:   capacity,
		refillRate: refillRate,
	}
}

func (rl *RateLimiter) Allow(clientID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	client, exists := rl.clients[clientID]

	if !exists {
		client = &ClientLimiter{
			tokens:     rl.capacity,
			lastRefill: now,
		}
		rl.clients[clientID] = client
	}

	elapsed := now.Sub(client.lastRefill).Seconds()
	newTokens := elapsed * rl.refillRate

	client.tokens += newTokens

	if client.tokens > rl.capacity {
		client.tokens = rl.capacity
	}

	client.lastRefill = now

	if client.tokens < 1 {
		return false
	}

	client.tokens--

	return true
}

func RateLimitMiddleware(limiter *RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		clientID := r.Header.Get("X-API-Key")

		if !limiter.Allow(clientID) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}