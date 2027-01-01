package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/middleware"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	"github.com/yourorg/notification-service/internal/service"
)

type NotificationHandler struct {
	notifs  *postgres.NotificationRepo
	tmpls   *postgres.TemplateRepo
	prefs   *postgres.PreferenceRepo
	service *service.NotificationService
}

func NewNotificationHandler(n *postgres.NotificationRepo, t *postgres.TemplateRepo, p *postgres.PreferenceRepo) *NotificationHandler {
	// Note: service is wired in main and attached via SetService if needed.
	return &NotificationHandler{notifs: n, tmpls: t, prefs: p}
}

func (h *NotificationHandler) SetService(s *service.NotificationService) { h.service = s }

type createNotifReq struct {
	Channel        string         `json:"channel" binding:"required,oneof=email sms push in_app"`
	Priority       string         `json:"priority"`
	Recipient      string         `json:"recipient" binding:"required"`
	RecipientName  string         `json:"recipient_name"`
	TemplateCode   string         `json:"template_code"`
	Locale         string         `json:"locale"`
	Subject        string         `json:"subject"`
	Body           string         `json:"body"`
	Variables      map[string]any `json:"variables"`
	Payload        map[string]any `json:"payload"`
	ScheduledAt    *time.Time     `json:"scheduled_at"`
	IdempotencyKey string         `json:"idempotency_key"`
	MaxAttempts    int            `json:"max_attempts"`
}

func (h *NotificationHandler) Create(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	var req createNotifReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if h.service == nil {
		response.Error(c, http.StatusInternalServerError, "internal", "service not wired")
		return
	}
	n, err := h.service.Create(c.Request.Context(), service.CreateNotificationRequest{
		OrgID: orgID, IdempotencyKey: req.IdempotencyKey,
		Channel: domain.Channel(req.Channel), Priority: domain.Priority(req.Priority),
		Recipient: req.Recipient, RecipientName: req.RecipientName,
		TemplateCode: req.TemplateCode, Locale: req.Locale,
		Subject: req.Subject, Body: req.Body, Variables: req.Variables, Payload: req.Payload,
		ScheduledAt: req.ScheduledAt, MaxAttempts: req.MaxAttempts,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.Created(c, n)
}

func (h *NotificationHandler) Get(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid id")
		return
	}
	n, err := h.notifs.GetByID(c.Request.Context(), orgID, id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	response.OK(c, n)
}

func (h *NotificationHandler) List(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	filters := map[string]any{
		"status":  c.Query("status"),
		"channel": c.Query("channel"),
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit > 100 {
		limit = 100
	}
	items, total, err := h.notifs.List(c.Request.Context(), orgID, filters, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.OK(c, gin.H{"items": items, "total": total, "limit": limit, "offset": offset})
}

func (h *NotificationHandler) Retry(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid id")
		return
	}
	n, err := h.notifs.GetByID(c.Request.Context(), orgID, id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	if n.Status != domain.StatusFailed && n.Status != domain.StatusSent {
		response.Error(c, http.StatusBadRequest, "invalid_state", "only failed or sent can be retried")
		return
	}
	_ = h.notifs.UpdateStatus(c.Request.Context(), n.ID, domain.StatusQueued, map[string]any{"error_message": ""})
	response.OK(c, gin.H{"retried": true})
}

func (h *NotificationHandler) Cancel(c *gin.Context) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid id")
		return
	}
	n, err := h.notifs.GetByID(c.Request.Context(), orgID, id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	if n.Status != domain.StatusPending && n.Status != domain.StatusQueued {
		response.Error(c, http.StatusBadRequest, "invalid_state", "cannot cancel in current status")
		return
	}
	_ = h.notifs.UpdateStatus(c.Request.Context(), n.ID, domain.StatusCancelled, nil)
	response.OK(c, gin.H{"cancelled": true})
}

func (h *NotificationHandler) SendEmail(c *gin.Context) { h.sendByChannel(c, domain.ChannelEmail) }
func (h *NotificationHandler) SendSMS(c *gin.Context)   { h.sendByChannel(c, domain.ChannelSMS) }
func (h *NotificationHandler) SendPush(c *gin.Context)  { h.sendByChannel(c, domain.ChannelPush) }

func (h *NotificationHandler) sendByChannel(c *gin.Context, ch domain.Channel) {
	orgID, ok := middleware.TenantFromContext(c)
	if !ok {
		return
	}
	var req createNotifReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	n, err := h.service.Create(c.Request.Context(), service.CreateNotificationRequest{
		OrgID: orgID, Channel: ch, Recipient: req.Recipient, RecipientName: req.RecipientName,
		TemplateCode: req.TemplateCode, Locale: req.Locale, Subject: req.Subject, Body: req.Body,
		Variables: req.Variables, Payload: req.Payload, ScheduledAt: req.ScheduledAt,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	response.Created(c, n)
}