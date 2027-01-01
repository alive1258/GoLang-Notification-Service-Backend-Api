package sms

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/provider"
)

type VonageProvider struct {
	apiKey, apiSecret, from string
	client                  *http.Client
}

func NewVonage(apiKey, apiSecret, from string) *VonageProvider {
	return &VonageProvider{
		apiKey: apiKey, apiSecret: apiSecret, from: from,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (v *VonageProvider) Name() string            { return "vonage" }
func (v *VonageProvider) Channel() domain.Channel { return domain.ChannelSMS }
func (v *VonageProvider) HealthCheck(ctx context.Context) error { return nil }

func (v *VonageProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	form := url.Values{}
	form.Set("api_key", v.apiKey)
	form.Set("api_secret", v.apiSecret)
	form.Set("from", v.from)
	form.Set("to", strings.TrimPrefix(req.Recipient, "+"))
	form.Set("text", req.Body)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://rest.nexmo.com/sms/json", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	var out struct {
		Messages []struct {
			Status    string `json:"status"`
			MessageID string `json:"message-id"`
			ErrorText string `json:"error-text"`
		} `json:"messages"`
	}
	_ = json.Unmarshal(raw, &out)
	if len(out.Messages) == 0 {
		return nil, fmt.Errorf("vonage: empty response")
	}
	m := out.Messages[0]
	if m.Status != "0" {
		return nil, fmt.Errorf("vonage error: %s", m.ErrorText)
	}
	return &provider.SendResult{
		ProviderMsgID: m.MessageID,
		Status:        domain.StatusSent,
	}, nil
}