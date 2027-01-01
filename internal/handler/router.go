package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	redisrepo "github.com/yourorg/notification-service/internal/repository/redis"
)

type Deps struct {
	Cfg          *config.Config
	UserRepo     *postgres.UserRepo
	APIKeyRepo   *postgres.APIKeyRepo
	NotifRepo    *postgres.NotificationRepo
	TemplateRepo *postgres.TemplateRepo
	PrefRepo     *postgres.PreferenceRepo
	DeviceRepo   *postgres.DeviceRepo
	Limiter      *redisrepo.RateLimiter
}

func RegisterRoutes(r *gin.Engine, d Deps) {
	r.Use(middleware.RequestID())

	v1 := r.Group("/api/v1")
	apiAuth := middleware.APIKeyAuth(d.APIKeyRepo, &d.Cfg.Auth)
	jwtAuth := middleware.JWTAuth(&d.Cfg.Auth)
	rate := middleware.RateLimit(d.Limiter, 120, 60*1e9) // 120/min

	// Auth
	authH := NewAuthHandler(d.UserRepo, d.Cfg)
	v1.POST("/auth/register", authH.Register)
	v1.POST("/auth/login", authH.Login)

	// API keys (JWT protected)
	keysH := NewAPIKeyHandler(d.APIKeyRepo, d.Cfg)
	keys := v1.Group("/api-keys", jwtAuth, middleware.RequireRole("owner", "admin"))
	keys.POST("", keysH.Create)
	keys.GET("", keysH.List)
	keys.DELETE("/:id", keysH.Delete)

	// Notifications (API key or JWT)
	notifH := NewNotificationHandler(d.NotifRepo, d.TemplateRepo, d.PrefRepo)
	n := v1.Group("/notifications", apiAuth, rate)
	n.POST("", notifH.Create)
	n.GET("", notifH.List)
	n.GET("/:id", notifH.Get)
	n.POST("/:id/retry", notifH.Retry)
	n.POST("/:id/cancel", notifH.Cancel)

	// Channel endpoints
	v1.POST("/email/send", apiAuth, rate, notifH.SendEmail)
	v1.POST("/sms/send", apiAuth, rate, notifH.SendSMS)
	v1.POST("/push/send", apiAuth, rate, notifH.SendPush)

	// Templates
	tH := NewTemplateHandler(d.TemplateRepo)
	tm := v1.Group("/templates", apiAuth, rate)
	tm.POST("", tH.Create)
	tm.GET("", tH.List)
	tm.GET("/:id", tH.Get)
	tm.PUT("/:id", tH.Update)
	tm.DELETE("/:id", tH.Delete)
	tm.POST("/:id/preview", tH.Preview)

	// Preferences (JWT)
	pH := NewPreferenceHandler(d.PrefRepo)
	prefs := v1.Group("/preferences", jwtAuth)
	prefs.GET("", pH.Get)
	prefs.PUT("", pH.Update)

	// Devices (JWT)
	dvH := NewDeviceHandler(d.DeviceRepo)
	dev := v1.Group("/push", jwtAuth)
	dev.POST("/register-device", dvH.Register)
	dev.DELETE("/devices/:id", dvH.Delete)

	// Webhooks (no auth, signature verified)
	whH := NewWebhookHandler(d.NotifRepo)
	v1.POST("/webhooks/email", whH.Email)
	v1.POST("/webhooks/sms", whH.SMS)
	v1.POST("/webhooks/push", whH.Push)
}