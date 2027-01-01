package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/pkg/response"
	redisrepo "github.com/yourorg/notification-service/internal/repository/redis"
)

func RateLimit(limiter *redisrepo.RateLimiter, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-API-Key")
		if key == "" {
			key = c.ClientIP()
		}
		ok, err := limiter.Allow(c.Request.Context(), key, limit, window)
		if err != nil {
			c.Next() // fail open
			return
		}
		if !ok {
			response.Error(c, http.StatusTooManyRequests, "rate_limited", "too many requests")
			c.Abort()
			return
		}
		c.Next()
	}
}