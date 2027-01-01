package email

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

type ResendProvider struct {
	apiKey string
	from   string
	client *http.Client
}

func NewResend(apiKey, from string) *ResendProvider {
	return &ResendProvider{
		apiKey: apiKey,
		from:   from,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (r *ResendProvider) Name() string            { return "resend" }
func (r *ResendProvider) Channel() domain.Channel { return domain.ChannelEmail }
func (r *ResendProvider) HealthCheck(ctx context.Context) error { return nil }

func (r *ResendProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	body := map[string]any{
		"from":    r.from,
		"to":      []string{req.Recipient},
		"subject": req.Subject,
		"html":    req.BodyHTML,
		"text":    req.Body,
	}
	if len(req.Attachments) > 0 {
		atts := make([]map[string]any, 0, len(req.Attachments))
		for _, a := range req.Attachments {
			atts = append(atts, map[string]any{
				"filename": a.Filename, "content_type": a.ContentType, "content": a.Data,
			})
		}
		body["attachments"] = atts
	}
	b, _ := json.Marshal(body)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+r.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("resend error: status %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return &provider.SendResult{
		ProviderMsgID: out.ID,
		Status:        domain.StatusSent,
	}, nil
}