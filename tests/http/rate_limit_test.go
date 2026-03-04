package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/vuhoangnam/agnos-middleware/internal/middleware"
)

func TestRateLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("RateLimit_Positive_And_Negative", func(t *testing.T) {
		r := gin.New()
		maxRequests := 3
		r.Use(middleware.NewRateLimiter(maxRequests, 2 * time.Second))

		r.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		})
		for i := 0; i < maxRequests; i++ {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/test", nil)
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code)
		}

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTooManyRequests, w.Code)
		assert.Contains(t, w.Body.String(), "Rate limit exceeded")
	})
}
