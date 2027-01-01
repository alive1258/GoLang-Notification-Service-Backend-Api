package email

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"

	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/provider"
)

type SESProvider struct {
	client *ses.Client
	from   string
}

func NewSES(client *ses.Client, from string) *SESProvider {
	return &SESProvider{client: client, from: from}
}

func (s *SESProvider) Name() string            { return "ses" }
func (s *SESProvider) Channel() domain.Channel { return domain.ChannelEmail }
func (s *SESProvider) HealthCheck(ctx context.Context) error { return nil }

func (s *SESProvider) Send(ctx context.Context, req provider.SendRequest) (*provider.SendResult, error) {
	body := &ses.SendEmailInput{
		Source: aws.String(s.from),
		Destination: &types.Destination{
			ToAddresses: []string{req.Recipient},
		},
		Message: &types.Message{
			Subject: &types.Content{Data: aws.String(req.Subject)},
			Body: &types.Body{
				Html: &types.Content{Data: aws.String(req.BodyHTML)},
				Text: &types.Content{Data: aws.String(req.Body)},
			},
		},
	}
	out, err := s.client.SendEmail(ctx, body)
	if err != nil {
		return nil, err
	}
	return &provider.SendResult{
		ProviderMsgID: aws.ToString(out.MessageId),
		Status:        domain.StatusSent,
	}, nil
}

var _ = fmt.Sprintf
var _ = time.Now