package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Notification struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID      `gorm:"type:uuid;index;not null"`
	IdempotencyKey string         `gorm:"index"`
	Channel        Channel        `gorm:"type:varchar(20);index;not null"`
	Priority       Priority       `gorm:"type:varchar(20);default:'normal'"`
	Status         Status         `gorm:"type:varchar(20);index;default:'pending'"`
	TemplateID     *uuid.UUID     `gorm:"type:uuid;index"`
	TemplateCode   string         `gorm:"index"`
	Recipient      string         `gorm:"index;not null"` // email/phone/device token
	RecipientName  string
	Subject        string
	Body           string
	Variables      datatypes.JSON `gorm:"type:jsonb"`
	Payload        datatypes.JSON `gorm:"type:jsonb"` // provider-specific
	Provider       string         `gorm:"type:varchar(50)"`
	ProviderMsgID  string         `gorm:"index"`
	ErrorMessage   string
	AttemptCount   int            `gorm:"default:0"`
	MaxAttempts    int            `gorm:"default:5"`
	ScheduledAt    *time.Time     `gorm:"index"`
	SentAt         *time.Time
	DeliveredAt    *time.Time
	ReadAt         *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type NotificationJob struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	NotificationID uuid.UUID `gorm:"type:uuid;index;not null"`
	QueueName      string    `gorm:"index"`
	Status         string    `gorm:"type:varchar(20);default:'queued'"`
	RunAt          time.Time `gorm:"index"`
	Attempt        int       `gorm:"default:0"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type NotificationAttempt struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	NotificationID uuid.UUID  `gorm:"type:uuid;index;not null"`
	AttemptNumber  int
	Provider       string
	Status         string // success|failed
	ErrorMessage   string
	ProviderMsgID  string
	DurationMs     int64
	CreatedAt      time.Time
}

type NotificationEvent struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	NotificationID uuid.UUID `gorm:"type:uuid;index;not null"`
	EventType      string    `gorm:"type:varchar(50);index"` // created|queued|sent|delivered|failed|read|cancelled
	Metadata       datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt      time.Time
}

// Transactional Outbox
type OutboxEvent struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey"`
	AggregateID uuid.UUID    `gorm:"type:uuid;index"`
	EventType   string       `gorm:"type:varchar(50);index"`
	Payload     datatypes.JSON `gorm:"type:jsonb"`
	Status      OutboxStatus `gorm:"type:varchar(20);index;default:'pending'"`
	Attempts    int          `gorm:"default:0"`
	PublishedAt *time.Time
	CreatedAt   time.Time
}