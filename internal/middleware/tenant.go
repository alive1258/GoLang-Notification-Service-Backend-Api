package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/pkg/response"
)

func TenantFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(CtxOrgID)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "missing tenant")
		return uuid.Nil, false
	}
	org, ok := v.(uuid.UUID)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid tenant")
		return uuid.Nil, false
	}
	return org, true
}