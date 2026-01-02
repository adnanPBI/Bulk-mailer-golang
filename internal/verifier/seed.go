package verifier

import (
	"context"
	"fmt"
	"time"
)

// SeedAccount represents a test email account for inbox verification
type SeedAccount struct {
	ID           int64     `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Password     string    `json:"-" db:"password"` // Never expose in JSON
	Provider     string    `json:"provider" db:"provider"` // gmail, outlook, etc.
	IMAPHost     string    `json:"imap_host" db:"imap_host"`
	IMAPPort     int       `json:"imap_port" db:"imap_port"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	LastChecked  *time.Time `json:"last_checked" db:"last_checked"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// SeedTestRun represents a complete inbox placement test
type SeedTestRun struct {
	ID              int64     `json:"id" db:"id"`
	ProviderID      int64     `json:"provider_id" db:"provider_id"`
	Subject         string    `json:"subject" db:"subject"`
	HTMLBody        string    `json:"html_body" db:"html_body"`
	TotalSeeds      int       `json:"total_seeds" db:"total_seeds"`
	SentCount       int       `json:"sent_count" db:"sent_count"`
	InboxCount      int       `json:"inbox_count" db:"inbox_count"`
	SpamCount       int       `json:"spam_count" db:"spam_count"`
	NotFoundCount   int       `json:"not_found_count" db:"not_found_count"`
	InboxRate       float64   `json:"inbox_rate" db:"inbox_rate"`
	Status          string    `json:"status" db:"status"` // pending, checking, completed
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	CompletedAt     *time.Time `json:"completed_at" db:"completed_at"`
}

// SeedTestResult represents individual seed test result
type SeedTestResult struct {
	ID            int64     `json:"id" db:"id"`
	TestRunID     int64     `json:"test_run_id" db:"test_run_id"`
	SeedAccountID int64     `json:"seed_account_id" db:"seed_account_id"`
	MessageID     string    `json:"message_id" db:"message_id"`
	Sent          bool      `json:"sent" db:"sent"`
	Found         bool      `json:"found" db:"found"`
	InInbox       bool      `json:"in_inbox" db:"in_inbox"`
	InSpam        bool      `json:"in_spam" db:"in_spam"`
	Folder        string    `json:"folder" db:"folder"`
	Error         string    `json:"error" db:"error"`
	CheckedAt     *time.Time `json:"checked_at" db:"checked_at"`
}

// DefaultSeedAccounts returns a list of recommended seed accounts to create
func DefaultSeedAccounts() []SeedAccount {
	return []SeedAccount{
		{
			Email:    "your-seed1@gmail.com",
			Provider: "gmail",
			IMAPHost: "imap.gmail.com",
			IMAPPort: 993,
			IsActive: false, // User must activate after adding credentials
		},
		{
			Email:    "your-seed2@gmail.com",
			Provider: "gmail",
			IMAPHost: "imap.gmail.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed1@outlook.com",
			Provider: "outlook",
			IMAPHost: "outlook.office365.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed2@outlook.com",
			Provider: "outlook",
			IMAPHost: "outlook.office365.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed@yahoo.com",
			Provider: "yahoo",
			IMAPHost: "imap.mail.yahoo.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed@aol.com",
			Provider: "aol",
			IMAPHost: "imap.aol.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed@icloud.com",
			Provider: "icloud",
			IMAPHost: "imap.mail.me.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed@protonmail.com",
			Provider: "protonmail",
			IMAPHost: "127.0.0.1", // Requires ProtonMail Bridge
			IMAPPort: 1143,
			IsActive: false,
		},
		{
			Email:    "your-seed@zoho.com",
			Provider: "zoho",
			IMAPHost: "imap.zoho.com",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed@gmx.de",
			Provider: "gmx",
			IMAPHost: "imap.gmx.net",
			IMAPPort: 993,
			IsActive: false,
		},
		{
			Email:    "your-seed@mail.com",
			Provider: "mail.com",
			IMAPHost: "imap.mail.com",
			IMAPPort: 993,
			IsActive: false,
		},
	}
}

// InboxPlacementTest conducts a full inbox placement test
type InboxPlacementTest struct {
	verifiers map[int64]*InboxVerifier
}

// NewInboxPlacementTest creates a new test coordinator
func NewInboxPlacementTest() *InboxPlacementTest {
	return &InboxPlacementTest{
		verifiers: make(map[int64]*InboxVerifier),
	}
}

// RunTest executes inbox placement test with seed accounts
func (t *InboxPlacementTest) RunTest(ctx context.Context, seeds []SeedAccount, messageIDs map[int64]string, waitMinutes int) ([]*VerificationResult, error) {
	results := make([]*VerificationResult, 0, len(seeds))

	for _, seed := range seeds {
		if !seed.IsActive {
			continue
		}

		msgID, exists := messageIDs[seed.ID]
		if !exists {
			continue
		}

		config := &IMAPConfig{
			Host:     seed.IMAPHost,
			Port:     seed.IMAPPort,
			Email:    seed.Email,
			Password: seed.Password,
			UseTLS:   true,
		}

		verifier := NewInboxVerifier(config)
		result, err := verifier.VerifyInboxPlacement(ctx, msgID, waitMinutes)
		
		if err != nil {
			result = &VerificationResult{
				Email:     seed.Email,
				MessageID: msgID,
				Error:     err.Error(),
				CheckedAt: time.Now(),
			}
		}

		results = append(results, result)
	}

	return results, nil
}

// GetInboxPlacementSummary returns a summary of test results by provider
func GetInboxPlacementSummary(results []*VerificationResult) map[string]*ProviderSummary {
	summary := make(map[string]*ProviderSummary)

	for _, r := range results {
		provider := getProviderFromEmail(r.Email)
		
		if _, exists := summary[provider]; !exists {
			summary[provider] = &ProviderSummary{
				Provider: provider,
			}
		}

		s := summary[provider]
		s.Total++

		if r.Found {
			s.Found++
			if r.InInbox {
				s.InInbox++
			}
			if r.InSpam {
				s.InSpam++
			}
		} else {
			s.NotFound++
		}

		if r.Error != "" {
			s.Errors++
		}
	}

	// Calculate rates
	for _, s := range summary {
		if s.Total > 0 {
			s.InboxRate = (float64(s.InInbox) / float64(s.Total)) * 100
			s.SpamRate = (float64(s.InSpam) / float64(s.Total)) * 100
		}
	}

	return summary
}

// ProviderSummary contains inbox placement stats per provider
type ProviderSummary struct {
	Provider  string  `json:"provider"`
	Total     int     `json:"total"`
	Found     int     `json:"found"`
	InInbox   int     `json:"in_inbox"`
	InSpam    int     `json:"in_spam"`
	NotFound  int     `json:"not_found"`
	Errors    int     `json:"errors"`
	InboxRate float64 `json:"inbox_rate"`
	SpamRate  float64 `json:"spam_rate"`
}

func getProviderFromEmail(email string) string {
	if len(email) == 0 {
		return "unknown"
	}

	atIndex := 0
	for i, c := range email {
		if c == '@' {
			atIndex = i
			break
		}
	}

	if atIndex == 0 {
		return "unknown"
	}

	domain := email[atIndex+1:]
	
	// Map domains to provider names
	providerMap := map[string]string{
		"gmail.com":      "Gmail",
		"outlook.com":    "Outlook",
		"hotmail.com":    "Outlook",
		"yahoo.com":      "Yahoo",
		"aol.com":        "AOL",
		"icloud.com":     "iCloud",
		"protonmail.com": "ProtonMail",
		"pm.me":          "ProtonMail",
		"zoho.com":       "Zoho",
		"gmx.de":         "GMX",
		"mail.com":       "Mail.com",
	}

	if provider, exists := providerMap[domain]; exists {
		return provider
	}

	return domain
}
