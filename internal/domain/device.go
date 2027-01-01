package domain

import (
	"time"

	"github.com/google/uuid"
)

type Device struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID `gorm:"type:uuid;index;not null"`
	OrganizationID uuid.UUID `gorm:"type:uuid;index;not null"`
	Platform       string    `gorm:"type:varchar(20)"` // ios|android|web
	Token          string    `gorm:"index;not null"`
	IsActive       bool      `gorm:"default:true"`
	LastSeenAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type NotificationPreference struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID              uuid.UUID `gorm:"type:uuid;uniqueIndex;not null"`
	EmailEnabled        bool      `gorm:"default:true"`
	SMSEnabled          bool      `gorm:"default:true"`
	PushEnabled         bool      `gorm:"default:true"`
	MarketingEnabled    bool      `gorm:"default:true"`
	TransactionalEnabled bool     `gorm:"default:true"`
	QuietHoursStart     string    `gorm:"type:varchar(5)"` // "22:00"
	QuietHoursEnd       string    `gorm:"type:varchar(5)"` // "07:00"
	Timezone            string    `gorm:"type:varchar(50);default:'UTC'"`
	PreferredLanguage   string    `gorm:"type:varchar(10);default:'en'"`
	UnsubscribedAll     bool      `gorm:"default:false"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type SuppressionList struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid;index"`
	Recipient      string    `gorm:"index;not null"`
	Channel        Channel   `gorm:"type:varchar(20)"`
	Reason         string    // bounce|complaint|unsubscribe|manual
	CreatedAt      time.Time
}