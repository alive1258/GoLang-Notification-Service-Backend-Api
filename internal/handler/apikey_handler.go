package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/pkg/crypto"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type APIKeyHandler struct {
	repo *postgres.APIKeyRepo
	cfg  *config.Config
}

func NewAPIKeyHandler(repo *postgres.APIKeyRepo, cfg *config.Config) *APIKeyHandler {
	return &APIKeyHandler{repo: repo, cfg: cfg}
}

type createKeyReq struct {
	Name   string `json:"name" binding:"required"`
	Scopes string `json:"scopes"`
}

func (h *APIKeyHandler) Create(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	var req createKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	raw, prefix, hash := crypto.GenerateAPIKey(h.cfg.Auth.APIKeyPepper)
	key := &domain.APIKey{
		ID: uuid.New(), OrganizationID: orgID, Name: req.Name,
		KeyPrefix: prefix, KeyHash: hash, Scopes: req.Scopes, IsActive: true,
	}
	if err := h.repo.Create(c.Request.Context(), key); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	// Return raw key ONCE
	response.Created(c, gin.H{"id": key.ID, "name": key.Name, "api_key": raw, "prefix": prefix})
}

func (h *APIKeyHandler) List(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	keys, err := h.repo.ListByOrg(c.Request.Context(), orgID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, keys)
}

func (h *APIKeyHandler) Delete(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid id")
		return
	}
	if err := h.repo.Revoke(c.Request.Context(), orgID, id); err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}