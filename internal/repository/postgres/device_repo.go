package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/yourorg/notification-service/internal/domain"
)

type DeviceRepo struct{ db *gorm.DB }

func NewDeviceRepo(db *gorm.DB) *DeviceRepo { return &DeviceRepo{db: db} }

func (r *DeviceRepo) Upsert(ctx context.Context, d *domain.Device) error {
	var existing domain.Device
	err := r.db.WithContext(ctx).Where("user_id = ? AND token = ?", d.UserID, d.Token).First(&existing).Error
	now := time.Now().UTC()
	if err == nil {
		existing.Platform = d.Platform
		existing.IsActive = true
		existing.LastSeenAt = &now
		return r.db.WithContext(ctx).Save(&existing).Error
	}
	d.LastSeenAt = &now
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *DeviceRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&domain.Device{}).Error
}

func (r *DeviceRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	var out []domain.Device
	err := r.db.WithContext(ctx).Where("user_id = ? AND is_active = true", userID).Find(&out).Error
	return out, err
}