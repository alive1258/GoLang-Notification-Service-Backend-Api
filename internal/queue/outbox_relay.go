package queue

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type OutboxRelay struct {
	repo      *postgres.OutboxRepo
	publisher *Publisher
	logger    *zap.Logger
}

func NewOutboxRelay(repo *postgres.OutboxRepo, pub *Publisher, logger *zap.Logger) *OutboxRelay {
	return &OutboxRelay{repo: repo, publisher: pub, logger: logger}
}

func (r *OutboxRelay) Start(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.poll(ctx)
		}
	}
}

func (r *OutboxRelay) poll(ctx context.Context) {
	events, err := r.repo.FetchPending(ctx, 100)
	if err != nil {
		r.logger.Error("fetch outbox failed", zap.Error(err))
		return
	}
	for _, ev := range events {
		if err := r.publisher.PublishJSON(ctx, "notification."+string(ev.EventType), ev.Payload); err != nil {
			_ = r.repo.IncrementAttempts(ctx, ev.ID.String())
			r.logger.Error("publish outbox failed", zap.String("id", ev.ID.String()), zap.Error(err))
			continue
		}
		_ = r.repo.MarkPublished(ctx, ev.ID.String())
	}
}