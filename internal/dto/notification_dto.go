package dto

import "time"

type CreateNotificationRequest struct {
	Channel        string         `json:"channel" binding:"required,oneof=email sms push in_app"`
	Priority       string         `json:"priority"`
	Recipient      string         `json:"recipient" binding:"required"`
	RecipientName  string         `json:"recipient_name"`
	TemplateCode   string         `json:"template_code"`
	Locale         string         `json:"locale"`
	Subject        string         `json:"subject"`
	Body           string         `json:"body"`
	Variables      map[string]any `json:"variables"`
	Payload        map[string]any `json:"payload"`
	ScheduledAt    *time.Time     `json:"scheduled_at"`
	IdempotencyKey string         `json:"idempotency_key"`
	MaxAttempts    int            `json:"max_attempts"`
}

type NotificationListResponse struct {
	Items  any   `json:"items"`
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}