package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
)

type PreferenceRepo struct{ db *gorm.DB }

func NewPreferenceRepo(db *gorm.DB) *PreferenceRepo { return &PreferenceRepo{db: db} }

func (r *PreferenceRepo) GetOrCreate(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreference, error) {
	var p domain.NotificationPreference
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&p).Error
	if err == nil {
		return &p, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	p = domain.NotificationPreference{
		ID: uuid.New(), UserID: userID,
		EmailEnabled: true, SMSEnabled: true, PushEnabled: true,
		MarketingEnabled: true, TransactionalEnabled: true,
		Timezone: "UTC", PreferredLanguage: "en",
	}
	if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PreferenceRepo) Update(ctx context.Context, p *domain.NotificationPreference) error {
	return r.db.WithContext(ctx).Save(p).Error
}