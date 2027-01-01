package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type NotificationTemplate struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID  `gorm:"type:uuid;index;not null"`
	Code           string     `gorm:"index;not null"` // unique per org+channel+locale
	Name           string
	Channel        Channel    `gorm:"type:varchar(20);not null"`
	Locale         string     `gorm:"type:varchar(10);default:'en'"`
	Subject        string     // email only
	Body           string     `gorm:"type:text;not null"` // supports {{var}}
	BodyHTML       string     `gorm:"type:text"`
	ActiveVersion  int        `gorm:"default:1"`
	IsActive       bool       `gorm:"default:true"`
	Variables      datatypes.JSON `gorm:"type:jsonb"` // ["name","order_id"]
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type TemplateVersion struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	TemplateID uuid.UUID `gorm:"type:uuid;index;not null"`
	Version    int
	Subject    string
	Body       string
	BodyHTML   string
	CreatedAt  time.Time
}