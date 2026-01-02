package smtp

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"sync"
	"time"

	"gopkg.in/gomail.v2"
	
	"github.com/yourusername/bulk-email-platform/internal/models"
)

type SMTPSender struct {
	config     *SMTPConfig
	dialer     *gomail.Dialer
	connPool   chan gomail.SendCloser
	poolSize   int
	mu         sync.Mutex
	rateLimit  int
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	UseTLS   bool
}

func NewSMTPSender(config map[string]interface{}) (*SMTPSender, error) {
	cfg, err := parseSMTPConfig(config)
	if err != nil {
		return nil, fmt.Errorf("parse SMTP config: %w", err)
	}

	dialer := gomail.NewDialer(cfg.Host, cfg.Port, cfg.Username, cfg.Password)
	
	if cfg.UseTLS {
		dialer.TLSConfig = &tls.Config{
			ServerName:         cfg.Host,
			InsecureSkipVerify: false,
		}
	}

	sender := &SMTPSender{
		config:    cfg,
		dialer:    dialer,
		poolSize:  10,
		connPool:  make(chan gomail.SendCloser, 10),
		rateLimit: 10, // 10 emails per second default
	}

	// Pre-warm connection pool
	go sender.initPool()

	return sender, nil
}

func (s *SMTPSender) initPool() {
	for i := 0; i < 3; i++ { // Start with 3 connections
		if conn, err := s.dialer.Dial(); err == nil {
			s.connPool <- conn
		}
	}
}

func (s *SMTPSender) Send(ctx context.Context, msg *models.Message) (*models.SendResult, error) {
	result := &models.SendResult{
		Provider:  s.Name(),
		Timestamp: time.Now(),
	}

	// Build gomail message
	m := gomail.NewMessage()
	
	// Set headers
	if msg.FromName != "" {
		m.SetHeader("From", fmt.Sprintf("%s <%s>", msg.FromName, msg.From))
	} else {
		m.SetHeader("From", msg.From)
	}
	
	if msg.ToName != "" {
		m.SetHeader("To", fmt.Sprintf("%s <%s>", msg.ToName, msg.To))
	} else {
		m.SetHeader("To", msg.To)
	}
	
	m.SetHeader("Subject", msg.Subject)
	
	if msg.ReplyTo != "" {
		m.SetHeader("Reply-To", msg.ReplyTo)
	}

	// Set custom headers
	for key, value := range msg.Headers {
		m.SetHeader(key, value)
	}

	// Set Message-ID if not provided
	if _, exists := msg.Headers["Message-ID"]; !exists {
		messageID := fmt.Sprintf("<%s@%s>", msg.ID, s.config.Host)
		m.SetHeader("Message-ID", messageID)
	}

	// Set body
	if msg.HTMLBody != "" && msg.TextBody != "" {
		m.SetBody("text/plain", msg.TextBody)
		m.AddAlternative("text/html", msg.HTMLBody)
	} else if msg.HTMLBody != "" {
		m.SetBody("text/html", msg.HTMLBody)
	} else {
		m.SetBody("text/plain", msg.TextBody)
	}

	// Add attachments using correct API
	for _, att := range msg.Attachments {
		content := att.Content // capture for closure
		m.Attach(att.Filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(content)
			return err
		}))
	}

	// Get connection from pool or create new one
	var sendCloser gomail.SendCloser
	var err error

	select {
	case sc := <-s.connPool:
		sendCloser = sc
	default:
		sendCloser, err = s.dialer.Dial()
		if err != nil {
			result.Error = fmt.Errorf("dial SMTP: %w", err)
			return result, result.Error
		}
	}

	// Send with context timeout
	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	errChan := make(chan error, 1)
	go func() {
		errChan <- gomail.Send(sendCloser, m)
	}()

	select {
	case <-sendCtx.Done():
		result.Error = fmt.Errorf("send timeout: %w", sendCtx.Err())
		sendCloser.Close()
		return result, result.Error
	case err := <-errChan:
		if err != nil {
			result.Error = fmt.Errorf("send email: %w", err)
			sendCloser.Close()
			return result, result.Error
		}
	}

	// Return connection to pool
	select {
	case s.connPool <- sendCloser:
	default:
		sendCloser.Close()
	}

	result.Success = true
	result.MessageID = msg.ID
	return result, nil
}

func (s *SMTPSender) Name() string {
	return fmt.Sprintf("SMTP-%s", s.config.Host)
}

func (s *SMTPSender) Type() models.ProviderType {
	return models.ProviderSMTP
}

func (s *SMTPSender) HealthCheck(ctx context.Context) error {
	conn, err := s.dialer.Dial()
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer conn.Close()
	return nil
}

func (s *SMTPSender) GetRateLimit() int {
	return s.rateLimit
}

func (s *SMTPSender) Close() error {
	close(s.connPool)
	for conn := range s.connPool {
		conn.Close()
	}
	return nil
}

func parseSMTPConfig(config map[string]interface{}) (*SMTPConfig, error) {
	cfg := &SMTPConfig{}
	
	var ok bool
	cfg.Host, ok = config["host"].(string)
	if !ok || cfg.Host == "" {
		return nil, fmt.Errorf("host is required")
	}
	
	portFloat, ok := config["port"].(float64)
	if !ok {
		return nil, fmt.Errorf("port is required")
	}
	cfg.Port = int(portFloat)
	
	cfg.Username, _ = config["username"].(string)
	cfg.Password, _ = config["password"].(string)
	cfg.UseTLS, _ = config["use_tls"].(bool)
	
	return cfg, nil
}
