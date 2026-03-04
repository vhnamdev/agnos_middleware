package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func NewRateLimiter(max int, expiration time.Duration) gin.HandlerFunc {
	hits := make(map[string]int)
	var mu sync.Mutex
	go func() {
		for {
			time.Sleep(expiration)
			mu.Lock()
			hits = make(map[string]int)
			mu.Unlock()
		}
	}()
	return func(c *gin.Context) {
		ip := c.ClientIP()
		mu.Lock()
		hits[ip]++
		currentHits := hits[ip]
		mu.Unlock()
		if currentHits > max {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			return
		}
		c.Next()
	}
}
