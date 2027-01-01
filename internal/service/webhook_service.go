package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type WebhookService struct {
	notifRepo *postgres.NotificationRepo
}

func NewWebhookService(repo *postgres.NotificationRepo) *WebhookService {
	return &WebhookService{notifRepo: repo}
}

type WebhookEvent struct {
	ProviderMsgID string `json:"provider_msg_id"`
	Status        string `json:"status"`
}

func (s *WebhookService) VerifySignature(body []byte, signature, secret string) bool {
	if secret == "" {
		return true // verification disabled
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

func (s *WebhookService) Process(ctx context.Context, body []byte) error {
	var ev WebhookEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return errors.New("invalid body")
	}
	if ev.ProviderMsgID == "" {
		return errors.New("missing provider_msg_id")
	}
	var n domain.Notification
	if err := s.notifRepo.DB().WithContext(ctx).
		Where("provider_msg_id = ?", ev.ProviderMsgID).First(&n).Error; err != nil {
		// Accept unknown to avoid provider retries.
		return nil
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
	if err := s.notifRepo.UpdateStatus(ctx, n.ID, status, fields); err != nil {
		return err
	}
	return s.notifRepo.AddEvent(ctx, nil, &domain.NotificationEvent{
		ID: uuid.New(), NotificationID: n.ID, EventType: string(status),
	})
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