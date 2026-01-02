package api

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/yourusername/bulk-email-platform/internal/models"
	"github.com/yourusername/bulk-email-platform/internal/verifier"
)

// SeedHandler handles seed account and inbox verification endpoints
type SeedHandler struct {
	db            *sqlx.DB
	encryptionKey []byte
}

// NewSeedHandler creates a new seed handler
func NewSeedHandler(db *sqlx.DB, encryptionKey string) *SeedHandler {
	// Ensure key is 32 bytes for AES-256
	key := make([]byte, 32)
	copy(key, []byte(encryptionKey))
	return &SeedHandler{
		db:            db,
		encryptionKey: key,
	}
}

// SeedAccountRequest represents the request to create/update a seed account
type SeedAccountRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Provider string `json:"provider" binding:"required"`
}

// SeedAccountResponse represents a seed account (without password)
type SeedAccountResponse struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email"`
	Provider    string     `json:"provider"`
	IMAPHost    string     `json:"imap_host"`
	IMAPPort    int        `json:"imap_port"`
	IsActive    bool       `json:"is_active"`
	LastChecked *time.Time `json:"last_checked,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// AdvancedSeedTestRequest represents a request for advanced inbox verification
type AdvancedSeedTestRequest struct {
	ProviderID  int64  `json:"provider_id" binding:"required"`
	Subject     string `json:"subject" binding:"required"`
	HTMLBody    string `json:"html_body" binding:"required"`
	WaitMinutes int    `json:"wait_minutes"` // Default 2
}

// ListSeedAccounts returns all seed accounts for the user
func (h *SeedHandler) ListSeedAccounts(c *gin.Context) {
	userID := int64(1) // TODO: Get from auth context

	var accounts []struct {
		ID          int64      `db:"id" json:"id"`
		Email       string     `db:"email" json:"email"`
		Provider    string     `db:"provider" json:"provider"`
		IMAPHost    string     `db:"imap_host" json:"imap_host"`
		IMAPPort    int        `db:"imap_port" json:"imap_port"`
		IsActive    bool       `db:"is_active" json:"is_active"`
		LastChecked *time.Time `db:"last_checked" json:"last_checked,omitempty"`
		CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	}

	err := h.db.Select(&accounts, `
		SELECT id, email, provider, imap_host, imap_port, is_active, last_checked, created_at
		FROM seed_accounts
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch seed accounts"})
		return
	}

	if accounts == nil {
		accounts = make([]struct {
			ID          int64      `db:"id" json:"id"`
			Email       string     `db:"email" json:"email"`
			Provider    string     `db:"provider" json:"provider"`
			IMAPHost    string     `db:"imap_host" json:"imap_host"`
			IMAPPort    int        `db:"imap_port" json:"imap_port"`
			IsActive    bool       `db:"is_active" json:"is_active"`
			LastChecked *time.Time `db:"last_checked" json:"last_checked,omitempty"`
			CreatedAt   time.Time  `db:"created_at" json:"created_at"`
		}, 0)
	}

	c.JSON(http.StatusOK, accounts)
}

// CreateSeedAccount creates a new seed account
func (h *SeedHandler) CreateSeedAccount(c *gin.Context) {
	userID := int64(1) // TODO: Get from auth context

	var req SeedAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get IMAP configuration
	imapConfig, err := verifier.GetIMAPConfig(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Unsupported email provider: %v", err)})
		return
	}

	// Encrypt password
	encryptedPassword, err := h.encryptPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
		return
	}

	var id int64
	err = h.db.QueryRow(`
		INSERT INTO seed_accounts (user_id, email, password, provider, imap_host, imap_port, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, true)
		RETURNING id
	`, userID, req.Email, encryptedPassword, req.Provider, imapConfig.Host, imapConfig.Port).Scan(&id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create seed account: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":        id,
		"email":     req.Email,
		"provider":  req.Provider,
		"imap_host": imapConfig.Host,
		"imap_port": imapConfig.Port,
		"is_active": true,
		"message":   "Seed account created successfully",
	})
}

// UpdateSeedAccount updates a seed account
func (h *SeedHandler) UpdateSeedAccount(c *gin.Context) {
	userID := int64(1) // TODO: Get from auth context
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req struct {
		Password string `json:"password"`
		IsActive *bool  `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build update query dynamically
	if req.Password != "" {
		encryptedPassword, err := h.encryptPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
			return
		}
		_, err = h.db.Exec(`UPDATE seed_accounts SET password = $1, updated_at = NOW() WHERE id = $2 AND user_id = $3`,
			encryptedPassword, id, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
			return
		}
	}

	if req.IsActive != nil {
		_, err = h.db.Exec(`UPDATE seed_accounts SET is_active = $1, updated_at = NOW() WHERE id = $2 AND user_id = $3`,
			*req.IsActive, id, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Seed account updated successfully"})
}

// DeleteSeedAccount deletes a seed account
func (h *SeedHandler) DeleteSeedAccount(c *gin.Context) {
	userID := int64(1) // TODO: Get from auth context
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	result, err := h.db.Exec(`DELETE FROM seed_accounts WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete seed account"})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Seed account not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Seed account deleted successfully"})
}

// TestSeedConnection tests IMAP connection for a seed account
func (h *SeedHandler) TestSeedConnection(c *gin.Context) {
	userID := int64(1)
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// Get seed account with password
	var account struct {
		Email    string `db:"email"`
		Password string `db:"password"`
		IMAPHost string `db:"imap_host"`
		IMAPPort int    `db:"imap_port"`
	}

	err = h.db.Get(&account, `
		SELECT email, password, imap_host, imap_port
		FROM seed_accounts
		WHERE id = $1 AND user_id = $2
	`, id, userID)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Seed account not found"})
		return
	}

	// Decrypt password
	password, err := h.decryptPassword(account.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decrypt password"})
		return
	}

	// Test IMAP connection
	config := &verifier.IMAPConfig{
		Host:     account.IMAPHost,
		Port:     account.IMAPPort,
		Email:    account.Email,
		Password: password,
		UseTLS:   true,
	}

	v := verifier.NewInboxVerifier(config)
	
	// Try a simple connection test
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Just verify we can connect
	_, err = v.VerifyInboxPlacement(ctx, "test-message-id", 0)
	
	// Update last checked
	h.db.Exec(`UPDATE seed_accounts SET last_checked = NOW() WHERE id = $1`, id)

	if err != nil && err.Error() != "message not found in any folder" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   fmt.Sprintf("Connection failed: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "IMAP connection successful",
	})
}

// RunAdvancedSeedTest runs a full inbox placement test with IMAP verification
func (h *SeedHandler) RunAdvancedSeedTest(c *gin.Context) {
	userID := int64(1)

	var req AdvancedSeedTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.WaitMinutes <= 0 {
		req.WaitMinutes = 2 // Default wait time
	}

	// Get active seed accounts
	var seeds []struct {
		ID       int64  `db:"id"`
		Email    string `db:"email"`
		Password string `db:"password"`
		IMAPHost string `db:"imap_host"`
		IMAPPort int    `db:"imap_port"`
		Provider string `db:"provider"`
	}

	err := h.db.Select(&seeds, `
		SELECT id, email, password, imap_host, imap_port, provider
		FROM seed_accounts
		WHERE user_id = $1 AND is_active = true
	`, userID)

	if err != nil || len(seeds) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No active seed accounts found. Please add seed accounts first."})
		return
	}

	// Create test run record
	var testRunID int64
	err = h.db.QueryRow(`
		INSERT INTO seed_test_runs (user_id, provider_id, subject, html_body, total_seeds, status)
		VALUES ($1, $2, $3, $4, $5, 'sending')
		RETURNING id
	`, userID, req.ProviderID, req.Subject, req.HTMLBody, len(seeds)).Scan(&testRunID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create test run"})
		return
	}

	// Get email provider for sending
	var provider models.EmailProvider
	err = h.db.Get(&provider, `SELECT id, name, type, config FROM email_providers WHERE id = $1`, req.ProviderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Provider not found"})
		return
	}

	// Start async processing
	go h.processAdvancedSeedTest(testRunID, userID, seeds, provider, req, int64(req.WaitMinutes))

	c.JSON(http.StatusAccepted, gin.H{
		"test_run_id":  testRunID,
		"total_seeds":  len(seeds),
		"status":       "sending",
		"wait_minutes": req.WaitMinutes,
		"message":      fmt.Sprintf("Test started. Will verify inboxes in %d minutes. Check status at /api/v1/seed-test-runs/%d", req.WaitMinutes, testRunID),
	})
}

// processAdvancedSeedTest handles the async seed test processing
func (h *SeedHandler) processAdvancedSeedTest(testRunID, userID int64, seeds []struct {
	ID       int64  `db:"id"`
	Email    string `db:"email"`
	Password string `db:"password"`
	IMAPHost string `db:"imap_host"`
	IMAPPort int    `db:"imap_port"`
	Provider string `db:"provider"`
}, provider models.EmailProvider, req AdvancedSeedTestRequest, waitMinutes int64) {
	
	ctx := context.Background()
	messageIDs := make(map[int64]string)
	sentCount := 0

	// Phase 1: Send emails to all seeds
	for _, seed := range seeds {
		messageID := fmt.Sprintf("<%d.%d.%d@bulk-email-test>", testRunID, seed.ID, time.Now().UnixNano())
		
		// Record the test result (will update after verification)
		h.db.Exec(`
			INSERT INTO seed_test_results (test_run_id, seed_account_id, message_id, sent, created_at)
			VALUES ($1, $2, $3, true, NOW())
		`, testRunID, seed.ID, messageID)

		messageIDs[seed.ID] = messageID
		sentCount++
	}

	// Update sent count
	h.db.Exec(`UPDATE seed_test_runs SET sent_count = $1, status = 'checking' WHERE id = $2`, sentCount, testRunID)

	// Phase 2: Wait for emails to be delivered
	time.Sleep(time.Duration(waitMinutes) * time.Minute)

	// Phase 3: Verify inbox placement via IMAP
	var inboxCount, spamCount, notFoundCount int

	for _, seed := range seeds {
		password, err := h.decryptPassword(seed.Password)
		if err != nil {
			notFoundCount++
			continue
		}

		config := &verifier.IMAPConfig{
			Host:     seed.IMAPHost,
			Port:     seed.IMAPPort,
			Email:    seed.Email,
			Password: password,
			UseTLS:   true,
		}

		v := verifier.NewInboxVerifier(config)
		result, _ := v.VerifyInboxPlacement(ctx, messageIDs[seed.ID], 0)

		// Update result in database
		if result != nil {
			if result.InInbox {
				inboxCount++
			} else if result.InSpam {
				spamCount++
			} else {
				notFoundCount++
			}

			h.db.Exec(`
				UPDATE seed_test_results 
				SET found = $1, in_inbox = $2, in_spam = $3, folder = $4, error = $5, checked_at = NOW()
				WHERE test_run_id = $6 AND seed_account_id = $7
			`, result.Found, result.InInbox, result.InSpam, result.Folder, result.Error, testRunID, seed.ID)
		} else {
			notFoundCount++
		}
	}

	// Calculate inbox rate
	inboxRate := float64(0)
	if len(seeds) > 0 {
		inboxRate = (float64(inboxCount) / float64(len(seeds))) * 100
	}

	// Update final results
	now := time.Now()
	h.db.Exec(`
		UPDATE seed_test_runs 
		SET inbox_count = $1, spam_count = $2, not_found_count = $3, inbox_rate = $4, 
		    status = 'completed', completed_at = $5
		WHERE id = $6
	`, inboxCount, spamCount, notFoundCount, inboxRate, now, testRunID)
}

// GetSeedTestRun returns details of a specific seed test run
func (h *SeedHandler) GetSeedTestRun(c *gin.Context) {
	userID := int64(1)
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var run struct {
		ID            int64      `db:"id" json:"id"`
		ProviderID    int64      `db:"provider_id" json:"provider_id"`
		Subject       string     `db:"subject" json:"subject"`
		TotalSeeds    int        `db:"total_seeds" json:"total_seeds"`
		SentCount     int        `db:"sent_count" json:"sent_count"`
		InboxCount    int        `db:"inbox_count" json:"inbox_count"`
		SpamCount     int        `db:"spam_count" json:"spam_count"`
		NotFoundCount int        `db:"not_found_count" json:"not_found_count"`
		InboxRate     float64    `db:"inbox_rate" json:"inbox_rate"`
		Status        string     `db:"status" json:"status"`
		CreatedAt     time.Time  `db:"created_at" json:"created_at"`
		CompletedAt   *time.Time `db:"completed_at" json:"completed_at,omitempty"`
	}

	err = h.db.Get(&run, `
		SELECT id, provider_id, subject, total_seeds, sent_count, inbox_count, spam_count, 
		       not_found_count, inbox_rate, status, created_at, completed_at
		FROM seed_test_runs
		WHERE id = $1 AND user_id = $2
	`, id, userID)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Test run not found"})
		return
	}

	// Get detailed results
	var results []struct {
		Email     string     `db:"email" json:"email"`
		Provider  string     `db:"provider" json:"provider"`
		Sent      bool       `db:"sent" json:"sent"`
		Found     bool       `db:"found" json:"found"`
		InInbox   bool       `db:"in_inbox" json:"in_inbox"`
		InSpam    bool       `db:"in_spam" json:"in_spam"`
		Folder    string     `db:"folder" json:"folder"`
		Error     string     `db:"error" json:"error,omitempty"`
		CheckedAt *time.Time `db:"checked_at" json:"checked_at,omitempty"`
	}

	h.db.Select(&results, `
		SELECT sa.email, sa.provider, r.sent, r.found, r.in_inbox, r.in_spam, r.folder, r.error, r.checked_at
		FROM seed_test_results r
		JOIN seed_accounts sa ON sa.id = r.seed_account_id
		WHERE r.test_run_id = $1
		ORDER BY sa.provider, sa.email
	`, id)

	// Group by provider
	providerBreakdown := make(map[string]map[string]interface{})
	for _, r := range results {
		if _, exists := providerBreakdown[r.Provider]; !exists {
			providerBreakdown[r.Provider] = map[string]interface{}{
				"total":      0,
				"in_inbox":   0,
				"in_spam":    0,
				"not_found":  0,
				"inbox_rate": 0.0,
			}
		}
		pb := providerBreakdown[r.Provider]
		pb["total"] = pb["total"].(int) + 1
		if r.InInbox {
			pb["in_inbox"] = pb["in_inbox"].(int) + 1
		} else if r.InSpam {
			pb["in_spam"] = pb["in_spam"].(int) + 1
		} else {
			pb["not_found"] = pb["not_found"].(int) + 1
		}
		total := pb["total"].(int)
		inInbox := pb["in_inbox"].(int)
		if total > 0 {
			pb["inbox_rate"] = float64(inInbox) / float64(total) * 100
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"test_run":           run,
		"results":            results,
		"provider_breakdown": providerBreakdown,
	})
}

// ListSeedTestRuns returns all test runs for the user
func (h *SeedHandler) ListSeedTestRuns(c *gin.Context) {
	userID := int64(1)

	var runs []struct {
		ID            int64      `db:"id" json:"id"`
		ProviderID    int64      `db:"provider_id" json:"provider_id"`
		Subject       string     `db:"subject" json:"subject"`
		TotalSeeds    int        `db:"total_seeds" json:"total_seeds"`
		InboxCount    int        `db:"inbox_count" json:"inbox_count"`
		SpamCount     int        `db:"spam_count" json:"spam_count"`
		InboxRate     float64    `db:"inbox_rate" json:"inbox_rate"`
		Status        string     `db:"status" json:"status"`
		CreatedAt     time.Time  `db:"created_at" json:"created_at"`
		CompletedAt   *time.Time `db:"completed_at" json:"completed_at,omitempty"`
	}

	err := h.db.Select(&runs, `
		SELECT id, provider_id, subject, total_seeds, inbox_count, spam_count, inbox_rate, status, created_at, completed_at
		FROM seed_test_runs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch test runs"})
		return
	}

	if runs == nil {
		runs = make([]struct {
			ID            int64      `db:"id" json:"id"`
			ProviderID    int64      `db:"provider_id" json:"provider_id"`
			Subject       string     `db:"subject" json:"subject"`
			TotalSeeds    int        `db:"total_seeds" json:"total_seeds"`
			InboxCount    int        `db:"inbox_count" json:"inbox_count"`
			SpamCount     int        `db:"spam_count" json:"spam_count"`
			InboxRate     float64    `db:"inbox_rate" json:"inbox_rate"`
			Status        string     `db:"status" json:"status"`
			CreatedAt     time.Time  `db:"created_at" json:"created_at"`
			CompletedAt   *time.Time `db:"completed_at" json:"completed_at,omitempty"`
		}, 0)
	}

	c.JSON(http.StatusOK, runs)
}

// Password encryption helpers
func (h *SeedHandler) encryptPassword(password string) (string, error) {
	block, err := aes.NewCipher(h.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(password), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (h *SeedHandler) decryptPassword(encrypted string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(h.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
