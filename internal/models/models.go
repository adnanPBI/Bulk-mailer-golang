package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// UUID is used by sender package
var _ = struct{}{}

// User represents a system user
type User struct {
	ID           int64     `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	APIKey       string    `json:"api_key" db:"api_key"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Provider types
type ProviderType string

const (
	ProviderSMTP     ProviderType = "smtp"
	ProviderSendGrid ProviderType = "sendgrid"
	ProviderMailgun  ProviderType = "mailgun"
	ProviderSES      ProviderType = "ses"
	ProviderPostmark ProviderType = "postmark"
)

// EmailProvider stores email provider configurations
type EmailProvider struct {
	ID           int64                  `json:"id" db:"id"`
	UserID       int64                  `json:"user_id" db:"user_id"`
	Name         string                 `json:"name" db:"name"`
	Type         ProviderType           `json:"type" db:"type"`
	Config       map[string]interface{} `json:"config" db:"config"`
	IsActive     bool                   `json:"is_active" db:"is_active"`
	IsVerified   bool                   `json:"is_verified" db:"is_verified"`
	DailyLimit   int                    `json:"daily_limit" db:"daily_limit"`
	SentToday    int                    `json:"sent_today" db:"sent_today"`
	LastUsedAt   sql.NullTime           `json:"last_used_at" db:"last_used_at"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

// SMTPConfig for SMTP providers
type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	UseTLS   bool   `json:"use_tls"`
}

// SendGridConfig for SendGrid
type SendGridConfig struct {
	APIKey string `json:"api_key"`
}

// MailgunConfig for Mailgun
type MailgunConfig struct {
	APIKey string `json:"api_key"`
	Domain string `json:"domain"`
	Region string `json:"region"` // us or eu
}

// SESConfig for Amazon SES
type SESConfig struct {
	Region          string `json:"region"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	ConfigSet       string `json:"config_set,omitempty"`
}

// IMAPConfig for bounce/reply handling
type IMAPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	UseTLS   bool   `json:"use_tls"`
}

// EmailList represents a recipient list
type EmailList struct {
	ID          int64     `json:"id" db:"id"`
	UserID      int64     `json:"user_id" db:"user_id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	TotalCount  int       `json:"total_count" db:"total_count"`
	ActiveCount int       `json:"active_count" db:"active_count"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Recipient represents an email recipient
type Recipient struct {
	ID              int64            `json:"id" db:"id"`
	ListID          int64            `json:"list_id" db:"list_id"`
	Email           string           `json:"email" db:"email"`
	FirstName       sql.NullString   `json:"first_name" db:"first_name"`
	LastName        sql.NullString   `json:"last_name" db:"last_name"`
	CustomFields    json.RawMessage  `json:"custom_fields" db:"custom_fields"`
	Status          RecipientStatus  `json:"status" db:"status"`
	IsBounced       bool             `json:"is_bounced" db:"is_bounced"`
	IsComplained    bool             `json:"is_complained" db:"is_complained"`
	IsUnsubscribed  bool             `json:"is_unsubscribed" db:"is_unsubscribed"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
}

type RecipientStatus string

const (
	RecipientActive       RecipientStatus = "active"
	RecipientBounced      RecipientStatus = "bounced"
	RecipientComplained   RecipientStatus = "complained"
	RecipientUnsubscribed RecipientStatus = "unsubscribed"
)

// Campaign represents an email campaign
type Campaign struct {
	ID            int64          `json:"id" db:"id"`
	UserID        int64          `json:"user_id" db:"user_id"`
	Name          string         `json:"name" db:"name"`
	Subject       string         `json:"subject" db:"subject"`
	FromEmail     string         `json:"from_email" db:"from_email"`
	FromName      string         `json:"from_name" db:"from_name"`
	ReplyTo       sql.NullString `json:"reply_to" db:"reply_to"`
	HTMLBody      string         `json:"html_body" db:"html_body"`
	TextBody      string         `json:"text_body" db:"text_body"`
	ProviderID    int64          `json:"provider_id" db:"provider_id"`
	ListID        int64          `json:"list_id" db:"list_id"`
	Status        CampaignStatus `json:"status" db:"status"`
	ScheduledAt   sql.NullTime   `json:"scheduled_at" db:"scheduled_at"`
	StartedAt     sql.NullTime   `json:"started_at" db:"started_at"`
	CompletedAt   sql.NullTime   `json:"completed_at" db:"completed_at"`
	TotalRecipients int          `json:"total_recipients" db:"total_recipients"`
	SentCount     int            `json:"sent_count" db:"sent_count"`
	FailedCount   int            `json:"failed_count" db:"failed_count"`
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at" db:"updated_at"`
}

type CampaignStatus string

const (
	CampaignDraft      CampaignStatus = "draft"
	CampaignScheduled  CampaignStatus = "scheduled"
	CampaignProcessing CampaignStatus = "processing"
	CampaignPaused     CampaignStatus = "paused"
	CampaignCompleted  CampaignStatus = "completed"
	CampaignFailed     CampaignStatus = "failed"
)

// DeliveryEvent tracks email lifecycle events
type DeliveryEvent struct {
	ID                int64            `json:"id" db:"id"`
	CampaignID        int64            `json:"campaign_id" db:"campaign_id"`
	RecipientEmail    string           `json:"recipient_email" db:"recipient_email"`
	Provider          string           `json:"provider" db:"provider"`
	ProviderMessageID sql.NullString   `json:"provider_message_id" db:"provider_message_id"`
	EventType         EventType        `json:"event_type" db:"event_type"`
	EventTimestamp    time.Time        `json:"event_timestamp" db:"event_timestamp"`
	RawPayload        json.RawMessage  `json:"raw_payload" db:"raw_payload"`
	ErrorMessage      sql.NullString   `json:"error_message" db:"error_message"`
	CreatedAt         time.Time        `json:"created_at" db:"created_at"`
}

type EventType string

const (
	EventSent       EventType = "sent"
	EventDelivered  EventType = "delivered"
	EventBounced    EventType = "bounced"
	EventComplained EventType = "complained"
	EventOpened     EventType = "opened"
	EventClicked    EventType = "clicked"
	EventFailed     EventType = "failed"
	EventDeferred   EventType = "deferred"
)

// SendJob represents a queued send job
type SendJob struct {
	ID            string          `json:"id"`
	CampaignID    int64           `json:"campaign_id"`
	RecipientID   int64           `json:"recipient_id"`
	RecipientEmail string         `json:"recipient_email"`
	Priority      int             `json:"priority"`
	Attempts      int             `json:"attempts"`
	MaxAttempts   int             `json:"max_attempts"`
	Status        string          `json:"status"`
	ErrorMessage  string          `json:"error_message,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty"`
}

// CampaignStats aggregates campaign metrics
type CampaignStats struct {
	CampaignID     int64   `json:"campaign_id"`
	TotalSent      int     `json:"total_sent"`
	Delivered      int     `json:"delivered"`
	Bounced        int     `json:"bounced"`
	Complained     int     `json:"complained"`
	Opened         int     `json:"opened"`
	Clicked        int     `json:"clicked"`
	Failed         int     `json:"failed"`
	DeliveryRate   float64 `json:"delivery_rate"`
	BounceRate     float64 `json:"bounce_rate"`
	OpenRate       float64 `json:"open_rate"`
	ClickRate      float64 `json:"click_rate"`
	ComplaintRate  float64 `json:"complaint_rate"`
}

// DNSRecord represents DNS authentication records
type DNSRecord struct {
	ID         int64      `json:"id" db:"id"`
	UserID     int64      `json:"user_id" db:"user_id"`
	Domain     string     `json:"domain" db:"domain"`
	RecordType string     `json:"record_type" db:"record_type"` // SPF, DKIM, DMARC
	RecordName string     `json:"record_name" db:"record_name"`
	RecordValue string    `json:"record_value" db:"record_value"`
	IsVerified bool       `json:"is_verified" db:"is_verified"`
	VerifiedAt sql.NullTime `json:"verified_at" db:"verified_at"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

// Message represents the actual email to be sent
type Message struct {
	ID            string
	From          string
	FromName      string
	To            string
	ToName        string
	ReplyTo       string
	Subject       string
	HTMLBody      string
	TextBody      string
	Headers       map[string]string
	Attachments   []Attachment
	CustomFields  map[string]interface{}
}

// Attachment represents an email attachment
type Attachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

// SendResult represents the result of a send operation
type SendResult struct {
	Success     bool
	MessageID   string
	Provider    string
	Error       error
	Timestamp   time.Time
	AttemptNum  int
}
