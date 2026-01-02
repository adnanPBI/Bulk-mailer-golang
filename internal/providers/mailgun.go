package providers

import (
	"context"
	"fmt"
	"time"

	"github.com/mailgun/mailgun-go/v4"

	"github.com/yourusername/bulk-email-platform/internal/models"
)

// MailgunSender implements Provider for Mailgun
type MailgunSender struct {
	client    *mailgun.MailgunImpl
	domain    string
	rateLimit int
}

// NewMailgunSender creates a new Mailgun sender
func NewMailgunSender(config map[string]interface{}) (*MailgunSender, error) {
	apiKey, ok := config["api_key"].(string)
	if !ok || apiKey == "" {
		return nil, fmt.Errorf("api_key is required for Mailgun")
	}

	domain, ok := config["domain"].(string)
	if !ok || domain == "" {
		return nil, fmt.Errorf("domain is required for Mailgun")
	}

	region, _ := config["region"].(string)

	mg := mailgun.NewMailgun(domain, apiKey)

	// Set EU region if specified
	if region == "eu" {
		mg.SetAPIBase(mailgun.APIBaseEU)
	}

	rateLimit := 100 // default
	if rl, ok := config["rate_limit"].(float64); ok {
		rateLimit = int(rl)
	}

	return &MailgunSender{
		client:    mg,
		domain:    domain,
		rateLimit: rateLimit,
	}, nil
}

func (m *MailgunSender) Send(ctx context.Context, msg *models.Message) (*models.SendResult, error) {
	result := &models.SendResult{
		Provider:  m.Name(),
		Timestamp: time.Now(),
	}

	from := msg.From
	if msg.FromName != "" {
		from = fmt.Sprintf("%s <%s>", msg.FromName, msg.From)
	}

	message := m.client.NewMessage(from, msg.Subject, msg.TextBody, msg.To)

	// Set HTML body
	if msg.HTMLBody != "" {
		message.SetHtml(msg.HTMLBody)
	}

	// Set Reply-To
	if msg.ReplyTo != "" {
		message.SetReplyTo(msg.ReplyTo)
	}

	// Add custom headers
	for key, value := range msg.Headers {
		message.AddHeader(key, value)
	}

	// Send
	_, messageID, err := m.client.Send(ctx, message)
	if err != nil {
		result.Error = fmt.Errorf("mailgun send: %w", err)
		return result, result.Error
	}

	result.Success = true
	result.MessageID = messageID

	return result, nil
}

func (m *MailgunSender) Name() string {
	return "Mailgun"
}

func (m *MailgunSender) Type() models.ProviderType {
	return models.ProviderMailgun
}

func (m *MailgunSender) HealthCheck(ctx context.Context) error {
	// Get domain info to verify connectivity
	_, err := m.client.GetDomain(ctx, m.domain)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	return nil
}

func (m *MailgunSender) GetRateLimit() int {
	return m.rateLimit
}

func (m *MailgunSender) Close() error {
	return nil
}
