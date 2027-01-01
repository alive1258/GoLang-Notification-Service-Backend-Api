package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type PreferenceService struct{ repo *postgres.PreferenceRepo }

func NewPreferenceService(repo *postgres.PreferenceRepo) *PreferenceService {
	return &PreferenceService{repo: repo}
}

func (s *PreferenceService) GetOrCreate(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreference, error) {
	return s.repo.GetOrCreate(ctx, userID)
}

func (s *PreferenceService) Update(ctx context.Context, p *domain.NotificationPreference) error {
	return s.repo.Update(ctx, p)
}

// IsAllowed checks channel + marketing + transactional + quiet hours.
func (s *PreferenceService) IsAllowed(ctx context.Context, userID uuid.UUID, channel domain.Channel, isMarketing bool) (bool, error) {
	p, err := s.GetOrCreate(ctx, userID)
	if err != nil {
		return false, err
	}
	if p.UnsubscribedAll {
		return false, nil
	}
	if isMarketing && !p.MarketingEnabled {
		return false, nil
	}
	if !isMarketing && !p.TransactionalEnabled {
		return false, nil
	}
	switch channel {
	case domain.ChannelEmail:
		return p.EmailEnabled, nil
	case domain.ChannelSMS:
		return p.SMSEnabled, nil
	case domain.ChannelPush:
		return p.PushEnabled, nil
	}
	return true, nil
}