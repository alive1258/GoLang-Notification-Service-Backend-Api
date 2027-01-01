package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/pkg/circuitbreaker"
	"github.com/yourorg/notification-service/internal/provider"
	"github.com/yourorg/notification-service/internal/queue"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type NotificationWorker struct {
	notifRepo *postgres.NotificationRepo
	publisher *queue.Publisher
	registry  *provider.Registry
	breakers  map[string]*circuitbreaker.Breaker
	mu        sync.RWMutex
	logger    *zap.Logger
}

func NewNotificationWorker(
	notifRepo *postgres.NotificationRepo,
	pub *queue.Publisher,
	registry *provider.Registry,
	logger *zap.Logger,
) *NotificationWorker {
	return &NotificationWorker{
		notifRepo: notifRepo, publisher: pub, registry: registry,
		breakers: map[string]*circuitbreaker.Breaker{}, logger: logger,
	}
}

func (w *NotificationWorker) getBreaker(providerName string) *circuitbreaker.Breaker {
	w.mu.Lock()
	defer w.mu.Unlock()
	b, ok := w.breakers[providerName]
	if !ok {
		b = circuitbreaker.New(5, 30*time.Second)
		w.breakers[providerName] = b
	}
	return b
}

// HandleCreated is invoked when the outbox relay publishes "created".
// It marks the notification queued and dispatches to the channel queue.
func (w *NotificationWorker) HandleCreated(ctx context.Context, body []byte) error {
	var ev struct {
		NotificationID string `json:"notification_id"`
	}
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	id, err := uuid.Parse(ev.NotificationID)
	if err != nil {
		return err
	}
	n, err := w.loadNotification(ctx, id)
	if err != nil {
		return err
	}
	if n.ScheduledAt != nil && n.ScheduledAt.After(time.Now().UTC()) {
		// Defer to scheduler worker
		_ = w.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusPending, map[string]any{})
		return nil
	}
	if err := w.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusQueued, nil); err != nil {
		return err
	}
	routingKey := routingKeyFor(n.Channel)
	if routingKey == "" {
		return fmt.Errorf("unsupported channel %s", n.Channel)
	}
	return w.publisher.PublishJSON(ctx, routingKey, map[string]any{"notification_id": n.ID.String()})
}

// HandleChannelJob delivers the notification through the provider chain.
func (w *NotificationWorker) HandleChannelJob(ctx context.Context, body []byte) error {
	var job struct {
		NotificationID string `json:"notification_id"`
	}
	if err := json.Unmarshal(body, &job); err != nil {
		return err
	}
	id, err := uuid.Parse(job.NotificationID)
	if err != nil {
		return err
	}
	n, err := w.loadNotification(ctx, id)
	if err != nil {
		return err
	}
	if n.Status == domain.StatusCancelled || n.Status == domain.StatusDelivered || n.Status == domain.StatusRead {
		return nil
	}

	if err := w.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusProcessing, nil); err != nil {
		return err
	}

	providers := w.registry.GetChain(n.Channel)
	if len(providers) == 0 {
		return fmt.Errorf("no provider registered for %s", n.Channel)
	}

	var lastErr error
	for _, p := range providers {
		breaker := w.getBreaker(p.Name())
		if !breaker.Allow() {
			lastErr = fmt.Errorf("circuit open for %s", p.Name())
			continue
		}
		req := provider.SendRequest{
			NotificationID: n.ID.String(),
			Recipient:      n.Recipient,
			RecipientName:  n.RecipientName,
			Subject:        n.Subject,
			Body:           n.Body,
			BodyHTML:       extractHTML(n.Payload),
			Payload:        extractMap(n.Payload),
		}
		start := time.Now()
		res, err := p.Send(ctx, req)
		dur := time.Since(start).Milliseconds()
		if err != nil {
			breaker.Failure()
			lastErr = err
			w.recordAttempt(ctx, n, p.Name(), "failed", err.Error(), "", dur)
			continue
		}
		breaker.Success()
		w.recordAttempt(ctx, n, p.Name(), "success", "", res.ProviderMsgID, dur)
		now := time.Now().UTC()
		_ = w.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusSent, map[string]any{
			"provider": p.Name(), "provider_msg_id": res.ProviderMsgID, "sent_at": now,
		})
		w.addEvent(ctx, n.ID, "sent")
		return nil
	}

	// All providers failed -> retry or DLQ
	return w.handleFailure(ctx, n, lastErr)
}

func (w *NotificationWorker) handleFailure(ctx context.Context, n *domain.Notification, cause error) error {
	newAttempt := n.AttemptCount + 1
	if newAttempt >= n.MaxAttempts {
		_ = w.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusFailed, map[string]any{
			"attempt_count": newAttempt, "error_message": errorString(cause),
		})
		w.addEvent(ctx, n.ID, "failed")
		// Send to DLQ by acking but not requeuing: publish to dlq explicitly
		_ = w.publisher.PublishJSON(ctx, "notification.dlq", map[string]any{"notification_id": n.ID.String()})
		return nil
	}
	_ = w.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusQueued, map[string]any{
		"attempt_count": newAttempt, "error_message": errorString(cause),
	})
	w.addEvent(ctx, n.ID, "retry_scheduled")
	delay := Backoff(newAttempt, 5*time.Second, 5*time.Minute)
	go func() {
		time.Sleep(delay)
		_ = w.publisher.PublishJSON(context.Background(), routingKeyFor(n.Channel), map[string]any{"notification_id": n.ID.String()})
	}()
	return nil
}

func (w *NotificationWorker) loadNotification(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	var n domain.Notification
	if err := w.notifRepo.DB().WithContext(ctx).Where("id = ?", id).First(&n).Error; err != nil {
		return nil, err
	}
	return &n, nil
}

func (w *NotificationWorker) recordAttempt(ctx context.Context, n *domain.Notification, providerName, status, errMsg, msgID string, durMs int64) {
	_ = w.notifRepo.AddAttempt(ctx, &domain.NotificationAttempt{
		ID: uuid.New(), NotificationID: n.ID, AttemptNumber: n.AttemptCount + 1,
		Provider: providerName, Status: status, ErrorMessage: errMsg, ProviderMsgID: msgID, DurationMs: durMs,
	})
}

func (w *NotificationWorker) addEvent(ctx context.Context, id uuid.UUID, typ string) {
	_ = w.notifRepo.AddEvent(ctx, nil, &domain.NotificationEvent{
		ID: uuid.New(), NotificationID: id, EventType: typ,
	})
}

func routingKeyFor(ch domain.Channel) string {
	switch ch {
	case domain.ChannelEmail:
		return queue.RoutingKeyEmail
	case domain.ChannelSMS:
		return queue.RoutingKeySMS
	case domain.ChannelPush:
		return queue.RoutingKeyPush
	}
	return ""
}

func extractHTML(payload []byte) string {
	var p map[string]any
	_ = json.Unmarshal(payload, &p)
	if v, ok := p["body_html"].(string); ok {
		return v
	}
	return ""
}

func extractMap(payload []byte) map[string]any {
	var p map[string]any
	_ = json.Unmarshal(payload, &p)
	if m, ok := p["payload"].(map[string]any); ok {
		return m
	}
	return nil
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

var ErrNotFound = errors.New("not found")