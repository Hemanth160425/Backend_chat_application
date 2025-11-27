package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// simple memory store
type limiter struct {
	Requests int
	Window   time.Time
}

var (
	rateLimitStore = make(map[string]*limiter)
	mu             sync.Mutex
)

func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		l, exists := rateLimitStore[ip]

		// if no entry exists → create one
		if !exists {
			rateLimitStore[ip] = &limiter{
				Requests: 1,
				Window:   time.Now().Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		// if window expired → reset
		if time.Now().After(l.Window) {
			l.Requests = 1
			l.Window = time.Now().Add(window)
			mu.Unlock()
			c.Next()
			return
		}

		// within same window
		if l.Requests >= maxRequests {
			mu.Unlock()

			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error": gin.H{
					"message": "rate limit exceeded",
					"code":    "RATE_LIMIT",
				},
				"trace_id": c.GetString("trace_id"),
				"timestamp": time.Now().Unix(),
			})
			c.Abort()
			return
		}

		// increment
		l.Requests++
		mu.Unlock()

		c.Next()
	}
}
