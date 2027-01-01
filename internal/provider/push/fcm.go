package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/provider"
)

type FCMProvider struct {
	serverKey string
	client    *http.Client
}

func NewFCM(serverKey string) *FCMProvider {
	return &FCMProvider{serverKey: serverKey, client: &http.Client{Timeout: 10 * time.Second}}
}

func (f *FCMProvider) Name() string            { return "fcm" }
func (f *FCMProvider) Channel() domain.Channel { return domain.ChannelPush }
func (f *FCMProvider) HealthCheck(ctx context.Context) error { return nil }

func (f *FCMProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	payload := map[string]any{
		"to": req.Recipient, // device token
		"notification": map[string]any{
			"title": req.Subject,
			"body":  req.Body,
		},
		"data": req.Payload,
	}
	b, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://fcm.googleapis.com/fcm/send", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "key="+f.serverKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := f.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("fcm error: status %d", resp.StatusCode)
	}
	return &provider.SendResult{
		ProviderMsgID: fmt.Sprintf("fcm-%d", time.Now().UnixNano()),
		Status:        domain.StatusSent,
	}, nil
}