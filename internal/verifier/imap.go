package verifier

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
)

// IMAPConfig holds IMAP server configuration for a provider
type IMAPConfig struct {
	Host     string
	Port     int
	Email    string
	Password string
	UseTLS   bool
}

// InboxVerifier checks if emails landed in inbox vs spam
type InboxVerifier struct {
	config *IMAPConfig
}

// VerificationResult contains the result of inbox placement check
type VerificationResult struct {
	Email           string    `json:"email"`
	MessageID       string    `json:"message_id"`
	Found           bool      `json:"found"`
	InInbox         bool      `json:"in_inbox"`
	InSpam          bool      `json:"in_spam"`
	Folder          string    `json:"folder"`
	CheckedAt       time.Time `json:"checked_at"`
	Error           string    `json:"error,omitempty"`
}

// NewInboxVerifier creates a new inbox verifier
func NewInboxVerifier(config *IMAPConfig) *InboxVerifier {
	return &InboxVerifier{config: config}
}

// VerifyInboxPlacement checks if a message is in inbox or spam
func (v *InboxVerifier) VerifyInboxPlacement(ctx context.Context, messageID string, waitMinutes int) (*VerificationResult, error) {
	result := &VerificationResult{
		Email:     v.config.Email,
		MessageID: messageID,
		CheckedAt: time.Now(),
	}

	// Connect to IMAP server
	c, err := v.connect()
	if err != nil {
		result.Error = fmt.Sprintf("connection failed: %v", err)
		return result, err
	}
	defer c.Logout()

	// Wait for email to arrive (with timeout)
	time.Sleep(time.Duration(waitMinutes) * time.Minute)

	// Check inbox first
	inboxFound, err := v.searchFolder(c, "INBOX", messageID)
	if err != nil {
		result.Error = fmt.Sprintf("inbox search failed: %v", err)
		return result, err
	}

	if inboxFound {
		result.Found = true
		result.InInbox = true
		result.Folder = "INBOX"
		return result, nil
	}

	// Check spam/junk folders
	spamFolders := v.getSpamFolders()
	for _, folder := range spamFolders {
		found, err := v.searchFolder(c, folder, messageID)
		if err != nil {
			// Folder might not exist, continue
			continue
		}
		if found {
			result.Found = true
			result.InSpam = true
			result.Folder = folder
			return result, nil
		}
	}

	// Not found in any folder
	result.Error = "message not found in any folder"
	return result, nil
}

// BatchVerify checks multiple messages
func (v *InboxVerifier) BatchVerify(ctx context.Context, messageIDs []string, waitMinutes int) ([]*VerificationResult, error) {
	results := make([]*VerificationResult, 0, len(messageIDs))
	
	for _, msgID := range messageIDs {
		result, _ := v.VerifyInboxPlacement(ctx, msgID, waitMinutes)
		results = append(results, result)
	}

	return results, nil
}

// connect establishes IMAP connection
func (v *InboxVerifier) connect() (*client.Client, error) {
	addr := fmt.Sprintf("%s:%d", v.config.Host, v.config.Port)
	
	var c *client.Client
	var err error

	if v.config.UseTLS {
		c, err = client.DialTLS(addr, nil)
	} else {
		c, err = client.Dial(addr)
	}

	if err != nil {
		return nil, fmt.Errorf("dial failed: %w", err)
	}

	// Login
	if err := c.Login(v.config.Email, v.config.Password); err != nil {
		c.Logout()
		return nil, fmt.Errorf("login failed: %w", err)
	}

	return c, nil
}

// searchFolder searches for a message by Message-ID in a specific folder
func (v *InboxVerifier) searchFolder(c *client.Client, folderName, messageID string) (bool, error) {
	// Select the folder
	_, err := c.Select(folderName, false)
	if err != nil {
		return false, fmt.Errorf("select folder %s: %w", folderName, err)
	}

	// Search for the message by Message-ID
	criteria := imap.NewSearchCriteria()
	criteria.Header.Set("Message-ID", messageID)

	ids, err := c.Search(criteria)
	if err != nil {
		return false, fmt.Errorf("search failed: %w", err)
	}

	return len(ids) > 0, nil
}

// getSpamFolders returns common spam/junk folder names for different providers
func (v *InboxVerifier) getSpamFolders() []string {
	email := strings.ToLower(v.config.Email)
	
	// Gmail
	if strings.Contains(email, "@gmail.com") {
		return []string{"[Gmail]/Spam", "[Google Mail]/Spam"}
	}
	
	// Outlook/Hotmail
	if strings.Contains(email, "@outlook.com") || strings.Contains(email, "@hotmail.com") {
		return []string{"Junk", "Junk Email"}
	}
	
	// Yahoo
	if strings.Contains(email, "@yahoo.com") {
		return []string{"Bulk Mail", "Spam"}
	}
	
	// iCloud
	if strings.Contains(email, "@icloud.com") {
		return []string{"Junk", "Deleted Messages"}
	}
	
	// ProtonMail
	if strings.Contains(email, "@protonmail.com") || strings.Contains(email, "@pm.me") {
		return []string{"Spam", "Trash"}
	}
	
	// AOL
	if strings.Contains(email, "@aol.com") {
		return []string{"Spam", "Bulk Mail"}
	}
	
	// Generic
	return []string{"Spam", "Junk", "Junk Email", "Bulk Mail"}
}

// GetIMAPConfig returns IMAP configuration for common email providers
func GetIMAPConfig(email, password string) (*IMAPConfig, error) {
	domain := strings.ToLower(email[strings.Index(email, "@")+1:])
	
	configs := map[string]*IMAPConfig{
		"gmail.com": {
			Host:     "imap.gmail.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"outlook.com": {
			Host:     "outlook.office365.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"hotmail.com": {
			Host:     "outlook.office365.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"yahoo.com": {
			Host:     "imap.mail.yahoo.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"aol.com": {
			Host:     "imap.aol.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"icloud.com": {
			Host:     "imap.mail.me.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"zoho.com": {
			Host:     "imap.zoho.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"gmx.de": {
			Host:     "imap.gmx.net",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
		"mail.com": {
			Host:     "imap.mail.com",
			Port:     993,
			Email:    email,
			Password: password,
			UseTLS:   true,
		},
	}

	config, exists := configs[domain]
	if !exists {
		return nil, fmt.Errorf("IMAP configuration not found for domain: %s", domain)
	}

	return config, nil
}

// CalculateInboxRate calculates the inbox placement rate from results
func CalculateInboxRate(results []*VerificationResult) float64 {
	if len(results) == 0 {
		return 0
	}

	inboxCount := 0
	for _, r := range results {
		if r.InInbox {
			inboxCount++
		}
	}

	return (float64(inboxCount) / float64(len(results))) * 100
}
