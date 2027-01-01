package postgres

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
)

type OutboxRepo struct{ db *gorm.DB }

func NewOutboxRepo(db *gorm.DB) *OutboxRepo { return &OutboxRepo{db: db} }

func (r *OutboxRepo) InsertTx(ctx context.Context, tx *gorm.DB, ev *domain.OutboxEvent) error {
	return tx.WithContext(ctx).Create(ev).Error
}

func (r *OutboxRepo) FetchPending(ctx context.Context, limit int) ([]domain.OutboxEvent, error) {
	var events []domain.OutboxEvent
	err := r.db.WithContext(ctx).
		Where("status = ? AND attempts < ?", domain.OutboxPending, 10).
		Order("created_at ASC").
		Limit(limit).
		Find(&events).Error
	return events, err
}

func (r *OutboxRepo) MarkPublished(ctx context.Context, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.OutboxEvent{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": domain.OutboxPublished, "published_at": now}).Error
}

func (r *OutboxRepo) IncrementAttempts(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Exec(
		"UPDATE outbox_events SET attempts = attempts + 1 WHERE id = ?", id).Error
}