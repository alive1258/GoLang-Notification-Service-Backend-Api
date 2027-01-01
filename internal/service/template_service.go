package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type TemplateService struct {
	repo   *postgres.TemplateRepo
	logger *zap.Logger
}

func NewTemplateService(repo *postgres.TemplateRepo, logger *zap.Logger) *TemplateService {
	return &TemplateService{repo: repo, logger: logger}
}

func (s *TemplateService) Create(ctx context.Context, t *domain.NotificationTemplate) error {
	if t.Code == "" || t.Channel == "" {
		return errors.New("code and channel are required")
	}
	return s.repo.Create(ctx, t)
}

func (s *TemplateService) Update(ctx context.Context, t *domain.NotificationTemplate) error {
	// Snapshot current version
	if err := s.repo.SnapshotVersion(ctx, t); err != nil {
		return err
	}
	t.ActiveVersion++
	return s.repo.Update(ctx, t)
}

func (s *TemplateService) Get(ctx context.Context, orgID, id uuid.UUID) (*domain.NotificationTemplate, error) {
	return s.repo.GetByID(ctx, orgID, id)
}

func (s *TemplateService) List(ctx context.Context, orgID uuid.UUID, channel string) ([]domain.NotificationTemplate, error) {
	return s.repo.List(ctx, orgID, channel)
}