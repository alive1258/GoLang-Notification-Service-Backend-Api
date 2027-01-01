package domain

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string
	Slug      string `gorm:"uniqueIndex"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type User struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid;index;not null"`
	Email          string    `gorm:"uniqueIndex;not null"`
	Phone          string    `gorm:"index"`
	PasswordHash   string
	FullName       string
	Role           Role   `gorm:"type:varchar(20);default:'member'"`
	EmailVerified  bool   `gorm:"default:false"`
	PhoneVerified  bool   `gorm:"default:false"`
	IsActive       bool   `gorm:"default:true"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time `gorm:"index"`
}

type APIKey struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid;index;not null"`
	Name           string
	KeyPrefix      string `gorm:"index;not null"` // first 8 chars for lookup
	KeyHash        string `gorm:"not null"`       // sha256(prefix+pepper)
	Scopes         string // comma-separated scopes
	IsActive       bool   `gorm:"default:true"`
	LastUsedAt     *time.Time
	ExpiresAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}