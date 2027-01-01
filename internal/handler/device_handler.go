package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type DeviceHandler struct{ repo *postgres.DeviceRepo }

func NewDeviceHandler(repo *postgres.DeviceRepo) *DeviceHandler { return &DeviceHandler{repo: repo} }

type registerDeviceReq struct {
	Platform string `json:"platform" binding:"required,oneof=ios android web"`
	Token    string `json:"token" binding:"required"`
}

func (h *DeviceHandler) Register(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserID).(uuid.UUID)
	orgID := c.MustGet(middleware.CtxOrgID).(uuid.UUID)
	var req registerDeviceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	d := &domain.Device{
		ID: uuid.New(), UserID: uid, OrganizationID: orgID,
		Platform: req.Platform, Token: req.Token, IsActive: true,
	}
	if err := h.repo.Upsert(c.Request.Context(), d); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.Created(c, d)
}

func (h *DeviceHandler) Delete(c *gin.Context) {
	uid := c.MustGet(middleware.CtxUserID).(uuid.UUID)
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.repo.Delete(c.Request.Context(), uid, id); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}