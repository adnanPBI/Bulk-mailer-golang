package providers

import (
	"context"
	"fmt"

	"github.com/yourusername/bulk-email-platform/internal/models"
	"github.com/yourusername/bulk-email-platform/internal/providers/smtp"
)

// Provider defines the interface all email providers must implement
type Provider interface {
	Send(ctx context.Context, msg *models.Message) (*models.SendResult, error)
	Name() string
	Type() models.ProviderType
	HealthCheck(ctx context.Context) error
	GetRateLimit() int
	Close() error
}

// Factory creates and caches provider instances
type Factory struct {
	creators  map[models.ProviderType]func(config map[string]interface{}) (Provider, error)
	instances map[int64]Provider
}

func NewFactory() *Factory {
	f := &Factory{
		creators:  make(map[models.ProviderType]func(config map[string]interface{}) (Provider, error)),
		instances: make(map[int64]Provider),
	}
	
	// Register all providers
	f.Register(models.ProviderSMTP, func(config map[string]interface{}) (Provider, error) {
		return smtp.NewSMTPSender(config)
	})
	
	f.Register(models.ProviderSendGrid, func(config map[string]interface{}) (Provider, error) {
		return NewSendGridSender(config)
	})
	
	f.Register(models.ProviderMailgun, func(config map[string]interface{}) (Provider, error) {
		return NewMailgunSender(config)
	})
	
	f.Register(models.ProviderSES, func(config map[string]interface{}) (Provider, error) {
		return NewSESSender(config)
	})

	f.Register(models.ProviderPostmark, func(config map[string]interface{}) (Provider, error) {
		return NewPostmarkSender(config)
	})
	
	return f
}

func (f *Factory) Register(providerType models.ProviderType, creator func(config map[string]interface{}) (Provider, error)) {
	f.creators[providerType] = creator
}

func (f *Factory) Create(providerType models.ProviderType, config map[string]interface{}) (Provider, error) {
	creator, exists := f.creators[providerType]
	if !exists {
		return nil, fmt.Errorf("provider type %s not supported", providerType)
	}
	return creator(config)
}

// CreateProvider creates a provider from an EmailProvider model
func (f *Factory) CreateProvider(ep *models.EmailProvider) (Provider, error) {
	return f.Create(ep.Type, ep.Config)
}

// GetOrCreate gets a cached provider or creates a new one
func (f *Factory) GetOrCreate(ep *models.EmailProvider) (Provider, error) {
	if p, exists := f.instances[ep.ID]; exists {
		return p, nil
	}

	p, err := f.CreateProvider(ep)
	if err != nil {
		return nil, err
	}

	f.instances[ep.ID] = p
	return p, nil
}

// Close closes all cached provider instances
func (f *Factory) Close() {
	for _, p := range f.instances {
		p.Close()
	}
}

// Common errors
var (
	ErrProviderNotSupported = fmt.Errorf("provider not supported")
	ErrInvalidConfig        = fmt.Errorf("invalid provider configuration")
	ErrRateLimitExceeded    = fmt.Errorf("rate limit exceeded")
	ErrConnectionFailed     = fmt.Errorf("connection failed")
)
