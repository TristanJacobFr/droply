package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    rate.Limit
	burst    int
	maxKeys  int
}

func NewRateLimiter(limit rate.Limit, burst int, maxKeys int) *RateLimiter {
	return &RateLimiter{
		visitors: make(map[string]*visitor),
		limit:    limit,
		burst:    burst,
		maxKeys:  maxKeys,
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	v, exists := rl.visitors[key]

	if !exists {
		if len(rl.visitors) >= rl.maxKeys {
			return false
		}

		v = &visitor{
			limiter: rate.NewLimiter(
				rl.limit,
				rl.burst,
			),
		}

		rl.visitors[key] = v
	}

	v.lastSeen = now

	return v.limiter.Allow()
}

func (rl *RateLimiter) Cleanup(maxAge time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	for key, v := range rl.visitors {
		if now.Sub(v.lastSeen) > maxAge {
			delete(rl.visitors, key)
		}
	}
}

func (rl *RateLimiter) StartCleanup(ctx context.Context, interval time.Duration, maxAge time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.Cleanup(maxAge)
		case <-ctx.Done():
			return
		}
	}
}

func (rl *RateLimiter) Middleware(keyFunc func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFunc(c)

		if !rl.Allow(key) {
			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				gin.H{
					"error": "Too many requests",
					"code":  "RATE_LIMITED",
				},
			)
			return
		}

		c.Next()
	}
}

func IPKey(c *gin.Context) string {
	return c.ClientIP()
}
