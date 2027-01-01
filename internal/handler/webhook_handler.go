package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/pkg/response"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type WebhookHandler struct{ notifRepo *postgres.NotificationRepo }

func NewWebhookHandler(repo *postgres.NotificationRepo) *WebhookHandler {
	return &WebhookHandler{notifRepo: repo}
}

func (h *WebhookHandler) Email(c *gin.Context) { h.handleProvider(c, "email") }
func (h *WebhookHandler) SMS(c *gin.Context)   { h.handleProvider(c, "sms") }
func (h *WebhookHandler) Push(c *gin.Context)  { h.handleProvider(c, "push") }

func (h *WebhookHandler) handleProvider(c *gin.Context, provider string) {
	body, err := c.GetRawData()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	secret := os.Getenv("WEBHOOK_SECRET_" + map[string]string{"email": "EMAIL", "sms": "SMS", "push": "PUSH"}[provider])
	if secret != "" {
		sig := c.GetHeader("X-Webhook-Signature")
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		expected := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			response.Error(c, http.StatusUnauthorized, "invalid_signature", "signature mismatch")
			return
		}
	}

	var ev struct {
		ProviderMsgID string `json:"provider_msg_id"`
		Status        string `json:"status"` // delivered|bounced|failed|read
	}
	if err := json.Unmarshal(body, &ev); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	// Find notification by provider msg id (in production, indexed lookup in repo)
	var n domain.Notification
	if err := h.notifRepo.DB().WithContext(c.Request.Context()).
		Where("provider_msg_id = ?", ev.ProviderMsgID).First(&n).Error; err != nil {
		response.OK(c, gin.H{"accepted": true}) // accept unknown to avoid retries
		return
	}
	status := mapWebhookStatus(ev.Status)
	fields := map[string]any{}
	now := time.Now().UTC()
	switch status {
	case domain.StatusDelivered:
		fields["delivered_at"] = now
	case domain.StatusRead:
		fields["read_at"] = now
	}
	_ = h.notifRepo.UpdateStatus(c.Request.Context(), n.ID, status, fields)
	_ = h.notifRepo.AddEvent(c.Request.Context(), nil, &domain.NotificationEvent{
		ID: uuid.New(), NotificationID: n.ID, EventType: string(status),
	})
	response.OK(c, gin.H{"accepted": true})
}

func mapWebhookStatus(s string) domain.Status {
	switch s {
	case "delivered":
		return domain.StatusDelivered
	case "read":
		return domain.StatusRead
	case "bounced", "failed":
		return domain.StatusFailed
	default:
		return domain.StatusSent
	}
}