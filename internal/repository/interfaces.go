package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/domain"
)

type UserRepository interface {
	CreateWithOrg(ctx context.Context, org *domain.Organization, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

type APIKeyRepository interface {
	Create(ctx context.Context, k *domain.APIKey) error
	ListByOrg(ctx context.Context, orgID uuid.UUID) ([]domain.APIKey, error)
	Revoke(ctx context.Context, orgID, id uuid.UUID) error
	Authenticate(ctx context.Context, raw, pepper string) (*domain.APIKey, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, n *domain.Notification) error
	GetByID(ctx context.Context, orgID, id uuid.UUID) (*domain.Notification, error)
	FindByIdempotencyKey(ctx context.Context, orgID uuid.UUID, key string) (*domain.Notification, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.Status, fields map[string]any) error
	List(ctx context.Context, orgID uuid.UUID, filters map[string]any, limit, offset int) ([]domain.Notification, int64, error)
	AddEvent(ctx context.Context, tx *gormTx, ev *domain.NotificationEvent) error
	AddAttempt(ctx context.Context, a *domain.NotificationAttempt) error
}

// gormTx is an alias to avoid importing gorm in this file for consumers.
// The concrete postgres repo accepts *gorm.DB via its own method signature;
// this interface is used only for documentation/testing seams.
type gormTx = any

type TemplateRepository interface {
	Create(ctx context.Context, t *domain.NotificationTemplate) error
	GetByID(ctx context.Context, orgID, id uuid.UUID) (*domain.NotificationTemplate, error)
	FindByCode(ctx context.Context, orgID uuid.UUID, code string, ch domain.Channel, locale string) (*domain.NotificationTemplate, error)
	List(ctx context.Context, orgID uuid.UUID, channel string) ([]domain.NotificationTemplate, error)
	Update(ctx context.Context, t *domain.NotificationTemplate) error
	Delete(ctx context.Context, orgID, id uuid.UUID) error
	SnapshotVersion(ctx context.Context, t *domain.NotificationTemplate) error
}

type PreferenceRepository interface {
	GetOrCreate(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreference, error)
	Update(ctx context.Context, p *domain.NotificationPreference) error
}

type DeviceRepository interface {
	Upsert(ctx context.Context, d *domain.Device) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Device, error)
}