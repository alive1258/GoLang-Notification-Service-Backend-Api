package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type DeviceService struct{ repo *postgres.DeviceRepo }

func NewDeviceService(repo *postgres.DeviceRepo) *DeviceService {
	return &DeviceService{repo: repo}
}

func (s *DeviceService) Register(ctx context.Context, orgID, userID uuid.UUID, platform, token string) (*domain.Device, error) {
	d := &domain.Device{
		ID: uuid.New(), UserID: userID, OrganizationID: orgID,
		Platform: platform, Token: token, IsActive: true,
	}
	if err := s.repo.Upsert(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DeviceService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *DeviceService) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	return s.repo.ListByUser(ctx, userID)
}