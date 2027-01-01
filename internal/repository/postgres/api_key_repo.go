package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/pkg/crypto"
)

type APIKeyRepo struct{ db *gorm.DB }

func NewAPIKeyRepo(db *gorm.DB) *APIKeyRepo { return &APIKeyRepo{db: db} }

func (r *APIKeyRepo) Create(ctx context.Context, k *domain.APIKey) error {
	return r.db.WithContext(ctx).Create(k).Error
}

func (r *APIKeyRepo) ListByOrg(ctx context.Context, orgID uuid.UUID) ([]domain.APIKey, error) {
	var keys []domain.APIKey
	err := r.db.WithContext(ctx).Where("organization_id = ?", orgID).Find(&keys).Error
	return keys, err
}

func (r *APIKeyRepo) Revoke(ctx context.Context, orgID, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.APIKey{}).
		Where("id = ? AND organization_id = ?", id, orgID).
		Update("is_active", false).Error
}

func (r *APIKeyRepo) Authenticate(ctx context.Context, raw, pepper string) (*domain.APIKey, error) {
	if len(raw) < 12 {
		return nil, errors.New("invalid key")
	}
	prefix := raw[:12]
	hash := crypto.HashAPIKey(raw, pepper)
	var k domain.APIKey
	err := r.db.WithContext(ctx).
		Where("key_prefix = ? AND key_hash = ? AND is_active = true", prefix, hash).
		First(&k).Error
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_ = r.db.WithContext(ctx).Model(&k).Update("last_used_at", now).Error
	return &k, nil
}