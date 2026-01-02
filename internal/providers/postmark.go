package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/yourusername/bulk-email-platform/internal/models"
)

// PostmarkSender implements Provider for Postmark (Best for transactional email)
type PostmarkSender struct {
	serverToken string
	httpClient  *http.Client
	rateLimit   int
}

type postmarkMessage struct {
	From     string `json:"From"`
	To       string `json:"To"`
	Subject  string `json:"Subject"`
	TextBody string `json:"TextBody,omitempty"`
	HtmlBody string `json:"HtmlBody,omitempty"`
	ReplyTo  string `json:"ReplyTo,omitempty"`
	Tag      string `json:"Tag,omitempty"`
}

type postmarkResponse struct {
	MessageID   string `json:"MessageID"`
	ErrorCode   int    `json:"ErrorCode"`
	Message     string `json:"Message"`
	SubmittedAt string `json:"SubmittedAt"`
}

// NewPostmarkSender creates a new Postmark sender
func NewPostmarkSender(config map[string]interface{}) (*PostmarkSender, error) {
	token, ok := config["server_token"].(string)
	if !ok {
		token, ok = config["api_key"].(string)
	}
	if !ok || token == "" {
		return nil, fmt.Errorf("server_token or api_key is required for Postmark")
	}

	rateLimit := 100
	if rl, ok := config["rate_limit"].(float64); ok {
		rateLimit = int(rl)
	}

	return &PostmarkSender{
		serverToken: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		rateLimit: rateLimit,
	}, nil
}

func (p *PostmarkSender) Send(ctx context.Context, msg *models.Message) (*models.SendResult, error) {
	result := &models.SendResult{
		Provider:  p.Name(),
		Timestamp: time.Now(),
	}

	from := msg.From
	if msg.FromName != "" {
		from = fmt.Sprintf("%s <%s>", msg.FromName, msg.From)
	}

	pmMsg := postmarkMessage{
		From:     from,
		To:       msg.To,
		Subject:  msg.Subject,
		TextBody: msg.TextBody,
		HtmlBody: msg.HTMLBody,
		ReplyTo:  msg.ReplyTo,
	}

	body, err := json.Marshal(pmMsg)
	if err != nil {
		result.Error = fmt.Errorf("marshal message: %w", err)
		return result, result.Error
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.postmarkapp.com/email", bytes.NewReader(body))
	if err != nil {
		result.Error = fmt.Errorf("create request: %w", err)
		return result, result.Error
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Postmark-Server-Token", p.serverToken)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("send request: %w", err)
		return result, result.Error
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var pmResp postmarkResponse
	json.Unmarshal(respBody, &pmResp)

	if resp.StatusCode != 200 || pmResp.ErrorCode != 0 {
		result.Error = fmt.Errorf("postmark error: %s (code: %d)", pmResp.Message, pmResp.ErrorCode)
		return result, result.Error
	}

	result.Success = true
	result.MessageID = pmResp.MessageID

	return result, nil
}

func (p *PostmarkSender) Name() string {
	return "Postmark"
}

func (p *PostmarkSender) Type() models.ProviderType {
	return models.ProviderPostmark
}

func (p *PostmarkSender) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.postmarkapp.com/server", nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Postmark-Server-Token", p.serverToken)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("health check request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("health check failed: status %d", resp.StatusCode)
	}

	return nil
}

func (p *PostmarkSender) GetRateLimit() int {
	return p.rateLimit
}

func (p *PostmarkSender) Close() error {
	return nil
}
