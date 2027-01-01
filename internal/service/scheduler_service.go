package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type SchedulerService struct {
	repo *postgres.NotificationRepo
}

func NewSchedulerService(repo *postgres.NotificationRepo) *SchedulerService {
	return &SchedulerService{repo: repo}
}

// Due returns notifications whose scheduled_at <= now and status pending.
func (s *SchedulerService) Due(ctx context.Context, now time.Time, limit int) ([]domain.Notification, error) {
	var out []domain.Notification
	err := s.repo.DB().WithContext(ctx).
		Where("status = ? AND scheduled_at IS NOT NULL AND scheduled_at <= ?", domain.StatusPending, now).
		Order("scheduled_at ASC").
		Limit(limit).
		Find(&out).Error
	return out, err
}

// MarkQueued transitions a notification to queued.
func (s *SchedulerService) MarkQueued(ctx context.Context, id uuid.UUID) error {
	return s.repo.UpdateStatus(ctx, id, domain.StatusQueued, nil)
}