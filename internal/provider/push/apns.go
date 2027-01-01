package push

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/provider"
)

type APNSProvider struct {
	host     string
	token    string
	topic    string
	client   *http.Client
}

func NewAPNS(host, token, topic string) *APNSProvider {
	return &APNSProvider{
		host: host, token: token, topic: topic,
		client: &http.Client{
			Timeout:   10 * time.Second,
			Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}},
		},
	}
}

func (a *APNSProvider) Name() string            { return "apns" }
func (a *APNSProvider) Channel() domain.Channel { return domain.ChannelPush }
func (a *APNSProvider) HealthCheck(ctx context.Context) error { return nil }

func (a *APNSProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	payload := map[string]any{
		"aps": map[string]any{
			"alert": map[string]any{"title": req.Subject, "body": req.Body},
			"sound": "default",
		},
	}
	b, _ := bytes.NewBuffer(nil), 0
	_ = b
	body, _ := jsonMarshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/3/device/%s", a.host, req.Recipient), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("authorization", "bearer "+a.token)
	httpReq.Header.Set("apns-topic", a.topic)
	httpReq.Header.Set("content-type", "application/json")

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("apns error: status %d", resp.StatusCode)
	}
	return &provider.SendResult{
		ProviderMsgID: fmt.Sprintf("apns-%d", time.Now().UnixNano()),
		Status:        domain.StatusSent,
	}, nil
}

func jsonMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
}