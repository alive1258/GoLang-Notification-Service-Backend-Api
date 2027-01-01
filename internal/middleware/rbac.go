package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/pkg/response"
)

func RequireRole(allowed ...string) gin.HandlerFunc {
	set := map[string]bool{}
	for _, r := range allowed {
		set[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get(CtxRole)
		if role == nil || !set[role.(string)] {
			response.Error(c, http.StatusForbidden, "forbidden", "insufficient role")
			c.Abort()
			return
		}
		c.Next()
	}
}