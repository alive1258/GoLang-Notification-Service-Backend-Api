package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

const (
	CtxUserID = "user_id"
	CtxOrgID  = "org_id"
	CtxRole   = "role"
	CtxScopes = "scopes"
)

type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	OrgID  uuid.UUID `json:"org_id"`
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

func JWTAuth(cfg *config.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			response.Error(c, http.StatusUnauthorized, "unauthorized", "missing token")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(h, "Bearer ")
		claims := &Claims{}
		tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !tok.Valid {
			response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid token")
			c.Abort()
			return
		}
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxOrgID, claims.OrgID)
		c.Set(CtxRole, claims.Role)
		c.Next()
	}
}

// APIKeyAuth authenticates external applications using X-API-Key.
func APIKeyAuth(repo *postgres.APIKeyRepo, cfg *config.AuthConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("X-API-Key")
		if raw == "" {
			response.Error(c, http.StatusUnauthorized, "unauthorized", "missing api key")
			c.Abort()
			return
		}
		key, err := repo.Authenticate(c.Request.Context(), raw, cfg.APIKeyPepper)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid api key")
			c.Abort()
			return
		}
		c.Set(CtxOrgID, key.OrganizationID)
		c.Set(CtxRole, "apikey")
		c.Set(CtxScopes, key.Scopes)
		c.Next()
	}
}