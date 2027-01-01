package provider

import (
	"context"

	"github.com/yourorg/notification-service/internal/domain"
)

type SendRequest struct {
	NotificationID string
	Recipient      string
	RecipientName  string
	Subject        string
	Body           string
	BodyHTML       string
	Variables      map[string]any
	Payload        map[string]any // push data, sms fields
	Attachments    []Attachment
	ProviderMsgID  string // for status callbacks
}

type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

type SendResult struct {
	ProviderMsgID string
	Status        domain.Status
	Raw           map[string]any
}

type Provider interface {
	Name() string
	Channel() domain.Channel
	Send(ctx context.Context, req SendRequest) (*SendResult, error)
	HealthCheck(ctx context.Context) error
}

type Registry struct {
	email  []Provider
	sms    []Provider
	push   []Provider
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Register(p Provider) {
	switch p.Channel() {
	case domain.ChannelEmail:
		r.email = append(r.email, p)
	case domain.ChannelSMS:
		r.sms = append(r.sms, p)
	case domain.ChannelPush:
		r.push = append(r.push, p)
	}
}

func (r *Registry) GetChain(ch domain.Channel) []Provider {
	switch ch {
	case domain.ChannelEmail:
		return r.email
	case domain.ChannelSMS:
		return r.sms
	case domain.ChannelPush:
		return r.push
	}
	return nil
}