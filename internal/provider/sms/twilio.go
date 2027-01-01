package sms

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/provider"
)

type TwilioProvider struct {
	sid, token, from string
	client           *http.Client
}

func NewTwilio(sid, token, from string) *TwilioProvider {
	return &TwilioProvider{sid: sid, token: token, from: from, client: &http.Client{Timeout: 10 * time.Second}}
}

func (t *TwilioProvider) Name() string            { return "twilio" }
func (t *TwilioProvider) Channel() domain.Channel { return domain.ChannelSMS }
func (t *TwilioProvider) HealthCheck(ctx context.Context) error { return nil }

func (t *TwilioProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	form := url.Values{}
	form.Set("To", req.Recipient)
	form.Set("From", t.from)
	form.Set("Body", req.Body)

	endpoint := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", t.sid)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.SetBasicAuth(t.sid, t.token)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := t.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("twilio error %d: %s", resp.StatusCode, string(body))
	}
	// Extract SID from JSON minimally
	bodyStr := string(body)
	idx := strings.Index(bodyStr, `"sid":"`)
	sid := ""
	if idx >= 0 {
		rest := bodyStr[idx+7:]
		if end := strings.Index(rest, `"`); end >= 0 {
			sid = rest[:end]
		}
	}
	return &provider.SendResult{ProviderMsgID: sid, Status: domain.StatusSent}, nil
}