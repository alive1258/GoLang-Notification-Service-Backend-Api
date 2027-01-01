package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
)

type NotificationRepo struct{ db *gorm.DB }

func NewNotificationRepo(db *gorm.DB) *NotificationRepo { return &NotificationRepo{db: db} }

func (r *NotificationRepo) DB() *gorm.DB { return r.db }

func (r *NotificationRepo) Create(ctx context.Context, n *domain.Notification) error {
	return r.db.WithContext(ctx).Create(n).Error
}

func (r *NotificationRepo) GetByID(ctx context.Context, orgID, id uuid.UUID) (*domain.Notification, error) {
	var n domain.Notification
	err := r.db.WithContext(ctx).
		Where("id = ? AND organization_id = ?", id, orgID).
		First(&n).Error
	return &n, err
}

func (r *NotificationRepo) FindByIdempotencyKey(ctx context.Context, orgID uuid.UUID, key string) (*domain.Notification, error) {
	if key == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var n domain.Notification
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND idempotency_key = ?", orgID, key).
		First(&n).Error
	return &n, err
}

func (r *NotificationRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.Status, fields map[string]any) error {
	updates := map[string]any{"status": status, "updated_at": time.Now().UTC()}
	for k, v := range fields {
		updates[k] = v
	}
	return r.db.WithContext(ctx).Model(&domain.Notification{}).Where("id = ?", id).Updates(updates).Error
}

func (r *NotificationRepo) List(ctx context.Context, orgID uuid.UUID, filters map[string]any, limit, offset int) ([]domain.Notification, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Notification{}).Where("organization_id = ?", orgID)
	if s, ok := filters["status"].(string); ok && s != "" {
		q = q.Where("status = ?", s)
	}
	if c, ok := filters["channel"].(string); ok && c != "" {
		q = q.Where("channel = ?", c)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []domain.Notification
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&items).Error
	return items, total, err
}

func (r *NotificationRepo) AddEvent(ctx context.Context, tx *gorm.DB, ev *domain.NotificationEvent) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(ev).Error
}

func (r *NotificationRepo) AddAttempt(ctx context.Context, a *domain.NotificationAttempt) error {
	return r.db.WithContext(ctx).Create(a).Error
}