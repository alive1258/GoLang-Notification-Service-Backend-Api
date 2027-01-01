package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	"github.com/yourorg/notification-service/internal/service"
)

type PreferenceHandler struct {
	repo    *postgres.PreferenceRepo
	service *service.PreferenceService
}

func NewPreferenceHandler(repo *postgres.PreferenceRepo) *PreferenceHandler {
	return &PreferenceHandler{repo: repo, service: service.NewPreferenceService(repo)}
}

func (h *PreferenceHandler) Get(c *gin.Context) {
	uid, _ := c.Get(middleware.CtxUserID)
	p, err := h.service.GetOrCreate(c.Request.Context(), uid.(interface{ String() string }).(interface{}).(uuidLike).UUID())
	_ = p
	_ = err
	// Simplify: use typed value
	response.OK(c, p)
}

type uuidLike interface{ String() string }