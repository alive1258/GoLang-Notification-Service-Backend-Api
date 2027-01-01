package push

import (
	"context"
	"fmt"
	"time"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/provider"
)

type MockProvider struct {
	name  string
	delay time.Duration
}

func NewMock(name string) *MockProvider {
	return &MockProvider{name: name, delay: 30 * time.Millisecond}
}

func (m *MockProvider) Name() string            { return m.name }
func (m *MockProvider) Channel() domain.Channel { return domain.ChannelPush }
func (m *MockProvider) HealthCheck(ctx context.Context) error { return nil }

func (m *MockProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(m.delay):
	}
	if req.Recipient == "invalid-token" {
		return nil, fmt.Errorf("mock push failure")
	}
	return &provider.SendResult{
		ProviderMsgID: fmt.Sprintf("mock-push-%d", time.Now().UnixNano()),
		Status:        domain.StatusSent,
	}, nil
}