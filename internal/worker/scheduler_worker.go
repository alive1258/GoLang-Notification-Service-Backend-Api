package worker

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/queue"
	"github.com/yourorg/notification-service/internal/repository/postgres"
	redisrepo "github.com/yourorg/notification-service/internal/repository/redis"
)

type SchedulerWorker struct {
	notifRepo *postgres.NotificationRepo
	publisher *queue.Publisher
	lock      *redisrepo.DistributedLock
	logger    *zap.Logger
}

func NewSchedulerWorker(repo *postgres.NotificationRepo, pub *queue.Publisher, lock *redisrepo.DistributedLock, logger *zap.Logger) *SchedulerWorker {
	return &SchedulerWorker{notifRepo: repo, publisher: pub, lock: lock, logger: logger}
}

func (s *SchedulerWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick(ctx)
		}
	}
}

func (s *SchedulerWorker) tick(ctx context.Context) {
	token, ok, err := s.lock.Acquire(ctx, "scheduler", 30*time.Second)
	if err != nil || !ok {
		return
	}
	defer s.lock.Release(ctx, "scheduler", token)

	now := time.Now().UTC()
	var due []domain.Notification
	if err := s.notifRepo.DB().WithContext(ctx).
		Where("status = ? AND scheduled_at IS NOT NULL AND scheduled_at <= ?", domain.StatusPending, now).
		Limit(100).Find(&due).Error; err != nil {
		s.logger.Error("scheduler query", zap.Error(err))
		return
	}
	for _, n := range due {
		_ = s.notifRepo.UpdateStatus(ctx, n.ID, domain.StatusQueued, nil)
		_ = s.publisher.PublishJSON(ctx, routingKeyFor(n.Channel), map[string]any{"notification_id": n.ID.String()})
	}
}