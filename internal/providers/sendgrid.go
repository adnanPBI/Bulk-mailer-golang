package providers

import (
	"context"
	"fmt"
	"time"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"

	"github.com/yourusername/bulk-email-platform/internal/models"
)

// SendGridSender implements Provider for SendGrid
type SendGridSender struct {
	client    *sendgrid.Client
	apiKey    string
	rateLimit int
}

// NewSendGridSender creates a new SendGrid sender
func NewSendGridSender(config map[string]interface{}) (*SendGridSender, error) {
	apiKey, ok := config["api_key"].(string)
	if !ok || apiKey == "" {
		return nil, fmt.Errorf("api_key is required for SendGrid")
	}

	rateLimit := 100 // default
	if rl, ok := config["rate_limit"].(float64); ok {
		rateLimit = int(rl)
	}

	return &SendGridSender{
		client:    sendgrid.NewSendClient(apiKey),
		apiKey:    apiKey,
		rateLimit: rateLimit,
	}, nil
}

func (s *SendGridSender) Send(ctx context.Context, msg *models.Message) (*models.SendResult, error) {
	result := &models.SendResult{
		Provider:  s.Name(),
		Timestamp: time.Now(),
	}

	from := mail.NewEmail(msg.FromName, msg.From)
	to := mail.NewEmail(msg.ToName, msg.To)

	message := mail.NewSingleEmail(from, msg.Subject, to, msg.TextBody, msg.HTMLBody)

	// Set Reply-To if provided
	if msg.ReplyTo != "" {
		replyTo := mail.NewEmail("", msg.ReplyTo)
		message.SetReplyTo(replyTo)
	}

	// Add custom headers
	for key, value := range msg.Headers {
		message.Headers[key] = value
	}

	// Send with context
	response, err := s.client.SendWithContext(ctx, message)
	if err != nil {
		result.Error = fmt.Errorf("sendgrid send: %w", err)
		return result, result.Error
	}

	if response.StatusCode >= 400 {
		result.Error = fmt.Errorf("sendgrid error: status %d, body: %s", response.StatusCode, response.Body)
		return result, result.Error
	}

	result.Success = true
	// Headers is a map[string][]string, not http.Header
	if ids, ok := response.Headers["X-Message-Id"]; ok && len(ids) > 0 {
		result.MessageID = ids[0]
	} else {
		result.MessageID = msg.ID
	}

	return result, nil
}

func (s *SendGridSender) Name() string {
	return "SendGrid"
}

func (s *SendGridSender) Type() models.ProviderType {
	return models.ProviderSendGrid
}

func (s *SendGridSender) HealthCheck(ctx context.Context) error {
	// Simple API check - verify the key is valid
	request := sendgrid.GetRequest(s.apiKey, "/v3/user/profile", "https://api.sendgrid.com")
	request.Method = "GET"

	response, err := sendgrid.MakeRequestWithContext(ctx, request)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	if response.StatusCode >= 400 {
		return fmt.Errorf("health check failed: status %d", response.StatusCode)
	}

	return nil
}

func (s *SendGridSender) GetRateLimit() int {
	return s.rateLimit
}

func (s *SendGridSender) Close() error {
	return nil
}
