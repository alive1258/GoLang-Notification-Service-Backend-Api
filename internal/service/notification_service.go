package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	redisrepo "github.com/yourorg/notification-service/internal/repository/redis"
)

type NotificationService struct {
	notifRepo  *postgres.NotificationRepo
	outboxRepo *postgres.OutboxRepo
	tmplRepo   *postgres.TemplateRepo
	prefRepo   *postgres.PreferenceRepo
	idem       *redisrepo.IdempotencyStore
	db         *gorm.DB
	logger     *zap.Logger
}

func NewNotificationService(
	notifRepo *postgres.NotificationRepo,
	outboxRepo *postgres.OutboxRepo,
	tmplRepo *postgres.TemplateRepo,
	prefRepo *postgres.PreferenceRepo,
	idem *redisrepo.IdempotencyStore,
	db *gorm.DB,
	logger *zap.Logger,
) *NotificationService {
	return &NotificationService{
		notifRepo: notifRepo, outboxRepo: outboxRepo, tmplRepo: tmplRepo,
		prefRepo: prefRepo, idem: idem, db: db, logger: logger,
	}
}

type CreateNotificationRequest struct {
	OrgID          uuid.UUID
	IdempotencyKey string
	Channel        domain.Channel
	Priority       domain.Priority
	Recipient      string
	RecipientName  string
	TemplateCode   string
	Locale         string
	Subject        string
	Body           string
	Variables      map[string]any
	Payload        map[string]any
	ScheduledAt    *time.Time
	MaxAttempts    int
}

func (s *NotificationService) Create(ctx context.Context, req CreateNotificationRequest) (*domain.Notification, error) {
	// 1. Idempotency (fast path via Redis)
	if req.IdempotencyKey != "" {
		if err := s.idem.SetNX(ctx, req.OrgID.String()+":"+req.IdempotencyKey, 10*time.Minute); err != nil {
			if errors.Is(err, redisrepo.ErrDuplicate) {
				existing, dbErr := s.notifRepo.FindByIdempotencyKey(ctx, req.OrgID, req.IdempotencyKey)
				if dbErr == nil {
					return existing, nil
				}
			}
			// Redis failure is non-fatal; rely on DB unique constraint later.
		}
	}

	// 2. Resolve template
	var subject, body, bodyHTML string
	subject, body = req.Subject, req.Body
	if req.TemplateCode != "" {
		locale := req.Locale
		if locale == "" {
			locale = "en"
		}
		tmpl, err := s.tmplRepo.FindByCode(ctx, req.OrgID, req.TemplateCode, req.Channel, locale)
		if err != nil {
			return nil, err
		}
		subject = render(tmpl.Subject, req.Variables)
		body = render(tmpl.Body, req.Variables)
		bodyHTML = render(tmpl.BodyHTML, req.Variables)
	}

	// 3. Preference checks (best effort; consumers of service pass recipient user ID later)
	// For production, resolve recipient -> user and consult preferences. Skipped in this skeleton.

	if req.MaxAttempts == 0 {
		req.MaxAttempts = 5
	}
	if req.Priority == "" {
		req.Priority = domain.PriorityNormal
	}

	varsJSON, _ := json.Marshal(req.Variables)
	payloadJSON, _ := json.Marshal(map[string]any{
		"body_html": bodyHTML,
		"payload":   req.Payload,
	})

	n := &domain.Notification{
		ID:             uuid.New(),
		OrganizationID: req.OrgID,
		IdempotencyKey: req.IdempotencyKey,
		Channel:        req.Channel,
		Priority:       req.Priority,
		Status:         domain.StatusPending,
		TemplateCode:   req.TemplateCode,
		Recipient:      req.Recipient,
		RecipientName:  req.RecipientName,
		Subject:        subject,
		Body:           body,
		Variables:      datatypes.JSON(varsJSON),
		Payload:        datatypes.JSON(payloadJSON),
		MaxAttempts:    req.MaxAttempts,
		ScheduledAt:    req.ScheduledAt,
	}

	// 4. Transaction: write notification + outbox event
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(n).Error; err != nil {
			return err
		}
		ev := &domain.OutboxEvent{
			ID:          uuid.New(),
			AggregateID: n.ID,
			EventType:   "created",
			Status:      domain.OutboxPending,
		}
		payload := map[string]any{"notification_id": n.ID.String()}
		b, _ := json.Marshal(payload)
		ev.Payload = datatypes.JSON(b)
		if err := s.outboxRepo.InsertTx(ctx, tx, ev); err != nil {
			return err
		}
		event := &domain.NotificationEvent{
			ID:             uuid.New(),
			NotificationID: n.ID,
			EventType:      "created",
		}
		return tx.Create(event).Error
	})
	if err != nil {
		return nil, err
	}
	return n, nil
}

// render replaces {{var}} placeholders.
func render(template string, vars map[string]any) string {
	out := template
	for k, v := range vars {
		var str string
		switch t := v.(type) {
		case string:
			str = t
		default:
			b, _ := json.Marshal(t)
			str = string(b)
		}
		out = replacePlaceholder(out, k, str)
	}
	return out
}

func replacePlaceholder(s, key, val string) string {
	needle := "{{" + key + "}}"
	needleSpaced := "{{ " + key + " }}"
	s = stringsReplaceAll(s, needle, val)
	s = stringsReplaceAll(s, needleSpaced, val)
	return s
}

func stringsReplaceAll(s, old, new string) string {
	// Avoid importing strings just for ReplaceAll? It's fine.
	return replaceAll(s, old, new)
}