package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
)

type TemplateRepo struct{ db *gorm.DB }

func NewTemplateRepo(db *gorm.DB) *TemplateRepo { return &TemplateRepo{db: db} }

func (r *TemplateRepo) Create(ctx context.Context, t *domain.NotificationTemplate) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *TemplateRepo) GetByID(ctx context.Context, orgID, id uuid.UUID) (*domain.NotificationTemplate, error) {
	var t domain.NotificationTemplate
	err := r.db.WithContext(ctx).Where("id = ? AND organization_id = ?", id, orgID).First(&t).Error
	return &t, err
}

func (r *TemplateRepo) FindByCode(ctx context.Context, orgID uuid.UUID, code string, ch domain.Channel, locale string) (*domain.NotificationTemplate, error) {
	var t domain.NotificationTemplate
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND code = ? AND channel = ? AND locale = ? AND is_active = true", orgID, code, ch, locale).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) && locale != "en" {
		// fallback to en
		err = r.db.WithContext(ctx).
			Where("organization_id = ? AND code = ? AND channel = ? AND locale = 'en' AND is_active = true", orgID, code, ch).
			First(&t).Error
	}
	return &t, err
}

func (r *TemplateRepo) List(ctx context.Context, orgID uuid.UUID, channel string) ([]domain.NotificationTemplate, error) {
	q := r.db.WithContext(ctx).Where("organization_id = ?", orgID)
	if channel != "" {
		q = q.Where("channel = ?", channel)
	}
	var out []domain.NotificationTemplate
	err := q.Find(&out).Error
	return out, err
}

func (r *TemplateRepo) Update(ctx context.Context, t *domain.NotificationTemplate) error {
	return r.db.WithContext(ctx).Save(t).Error
}

func (r *TemplateRepo) Delete(ctx context.Context, orgID, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ? AND organization_id = ?", id, orgID).Delete(&domain.NotificationTemplate{}).Error
}

func (r *TemplateRepo) SnapshotVersion(ctx context.Context, t *domain.NotificationTemplate) error {
	v := &domain.TemplateVersion{
		ID: uuid.New(), TemplateID: t.ID, Version: t.ActiveVersion,
		Subject: t.Subject, Body: t.Body, BodyHTML: t.BodyHTML,
	}
	return r.db.WithContext(ctx).Create(v).Error
}