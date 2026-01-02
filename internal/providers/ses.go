package providers

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"

	"github.com/yourusername/bulk-email-platform/internal/models"
)

// SESSender implements Provider for Amazon SES
type SESSender struct {
	client    *ses.Client
	region    string
	rateLimit int
}

// NewSESSender creates a new Amazon SES sender
func NewSESSender(config map[string]interface{}) (*SESSender, error) {
	region, ok := config["region"].(string)
	if !ok || region == "" {
		region = "us-east-1"
	}

	accessKeyID, _ := config["access_key_id"].(string)
	secretAccessKey, _ := config["secret_access_key"].(string)

	var cfg aws.Config
	var err error

	if accessKeyID != "" && secretAccessKey != "" {
		// Use explicit credentials
		cfg, err = awsconfig.LoadDefaultConfig(context.Background(),
			awsconfig.WithRegion(region),
			awsconfig.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
			),
		)
	} else {
		// Use default credentials chain (IAM role, environment, etc.)
		cfg, err = awsconfig.LoadDefaultConfig(context.Background(),
			awsconfig.WithRegion(region),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}

	rateLimit := 14 // SES default rate for sandbox is 14/sec
	if rl, ok := config["rate_limit"].(float64); ok {
		rateLimit = int(rl)
	}

	return &SESSender{
		client:    ses.NewFromConfig(cfg),
		region:    region,
		rateLimit: rateLimit,
	}, nil
}

func (s *SESSender) Send(ctx context.Context, msg *models.Message) (*models.SendResult, error) {
	result := &models.SendResult{
		Provider:  s.Name(),
		Timestamp: time.Now(),
	}

	source := msg.From
	if msg.FromName != "" {
		source = fmt.Sprintf("%s <%s>", msg.FromName, msg.From)
	}

	input := &ses.SendEmailInput{
		Source: aws.String(source),
		Destination: &types.Destination{
			ToAddresses: []string{msg.To},
		},
		Message: &types.Message{
			Subject: &types.Content{
				Data:    aws.String(msg.Subject),
				Charset: aws.String("UTF-8"),
			},
			Body: &types.Body{},
		},
	}

	// Add text body
	if msg.TextBody != "" {
		input.Message.Body.Text = &types.Content{
			Data:    aws.String(msg.TextBody),
			Charset: aws.String("UTF-8"),
		}
	}

	// Add HTML body
	if msg.HTMLBody != "" {
		input.Message.Body.Html = &types.Content{
			Data:    aws.String(msg.HTMLBody),
			Charset: aws.String("UTF-8"),
		}
	}

	// Add Reply-To
	if msg.ReplyTo != "" {
		input.ReplyToAddresses = []string{msg.ReplyTo}
	}

	output, err := s.client.SendEmail(ctx, input)
	if err != nil {
		result.Error = fmt.Errorf("ses send: %w", err)
		return result, result.Error
	}

	result.Success = true
	result.MessageID = *output.MessageId

	return result, nil
}

func (s *SESSender) Name() string {
	return "Amazon-SES"
}

func (s *SESSender) Type() models.ProviderType {
	return models.ProviderSES
}

func (s *SESSender) HealthCheck(ctx context.Context) error {
	// Get send quota to verify credentials
	_, err := s.client.GetSendQuota(ctx, &ses.GetSendQuotaInput{})
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	return nil
}

func (s *SESSender) GetRateLimit() int {
	return s.rateLimit
}

func (s *SESSender) Close() error {
	return nil
}
