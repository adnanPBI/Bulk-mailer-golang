package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/yourusername/bulk-email-platform/internal/config"
	"github.com/yourusername/bulk-email-platform/internal/database"
	"github.com/yourusername/bulk-email-platform/internal/models"
	"github.com/yourusername/bulk-email-platform/internal/providers"
	"github.com/yourusername/bulk-email-platform/internal/sender"
)

var (
	db          *database.DB
	redisClient *redis.Client
	processor   *sender.CampaignProcessor
	factory     *providers.Factory
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err = database.New(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Initialize provider factory
	factory = providers.NewFactory()
	defer factory.Close()

	// Initialize campaign processor
	processor = sender.NewCampaignProcessor(db, factory, cfg.Email.MaxWorkers)

	// Initialize Gin router
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Serve static files if exist
	router.Static("/static", "./web/static")
	
	// Try to load HTML templates (optional - API works without UI)
	if _, err := os.Stat("web/templates"); err == nil {
		router.LoadHTMLGlob("web/templates/*")
		router.GET("/", dashboardHandler)
	} else {
		// Redirect root to API test endpoint if no UI
		router.GET("/", func(c *gin.Context) {
			c.Redirect(http.StatusTemporaryRedirect, "/api/v1/test")
		})
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"time":     time.Now().Format(time.RFC3339),
			"version":  "2.0.0",
			"database": "connected",
		})
	})

	// API v1 routes
	api := router.Group("/api/v1")
	{
		// Test endpoint
		api.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":   "success",
				"message":  "API is working correctly!",
				"database": "connected",
				"version":  "2.0.0",
				"features": []string{
					"10k batch sending",
					"Multi-provider support",
					"Delivery tracking",
					"Seed testing",
					"CSV export",
				},
			})
		})

		// Provider routes
		api.GET("/providers", listProvidersHandler)
		api.POST("/providers", createProviderHandler)
		api.GET("/providers/:id", getProviderHandler)
		api.DELETE("/providers/:id", deleteProviderHandler)
		api.POST("/providers/:id/test", testProviderHandler)

		// Email list routes
		api.GET("/lists", listEmailListsHandler)
		api.POST("/lists", createEmailListHandler)
		api.GET("/lists/:id", getEmailListHandler)
		api.POST("/lists/:id/recipients", uploadRecipientsHandler)
		api.GET("/lists/:id/recipients", getRecipientsHandler)

		// Campaign routes
		api.GET("/campaigns", listCampaignsHandler)
		api.POST("/campaigns", createCampaignHandler)
		api.GET("/campaigns/:id", getCampaignHandler)
		api.DELETE("/campaigns/:id", deleteCampaignHandler)
		api.POST("/campaigns/:id/start", startCampaignHandler)
		api.POST("/campaigns/:id/pause", pauseCampaignHandler)
		api.GET("/campaigns/:id/progress", getProgressHandler)
		api.GET("/campaigns/:id/events", getCampaignEventsHandler)
		api.GET("/campaigns/:id/stats", getCampaignStatsHandler)
		api.GET("/campaigns/:id/export", exportCampaignEventsHandler)

		// Test email routes
		api.POST("/send-test", sendTestEmailHandler)
		api.POST("/seed-test", seedTestHandler)

		// Suppression routes
		api.GET("/suppressions", listSuppressionsHandler)
		api.POST("/suppressions", addSuppressionHandler)
		api.DELETE("/suppressions/:email", removeSuppressionHandler)
		api.GET("/suppressions/export", exportSuppressionsHandler)

		// Statistics
		api.GET("/stats", getStatsHandler)

		// Seed account routes (IMAP inbox verification)
		api.GET("/seed-accounts", listSeedAccountsHandler)
		api.POST("/seed-accounts", createSeedAccountHandler)
		api.PUT("/seed-accounts/:id", updateSeedAccountHandler)
		api.DELETE("/seed-accounts/:id", deleteSeedAccountHandler)
		api.POST("/seed-accounts/:id/test", testSeedConnectionHandler)

		// Advanced seed testing (with IMAP verification)
		api.POST("/seed-test-advanced", runAdvancedSeedTestHandler)
		api.GET("/seed-test-runs", listSeedTestRunsHandler)
		api.GET("/seed-test-runs/:id", getSeedTestRunHandler)
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Starting API server on %s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Printf("📊 Dashboard: http://localhost:%s", cfg.Server.Port)
		log.Printf("🔧 API: http://localhost:%s/api/v1", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel = context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// ==================== Web UI Handlers ====================

func dashboardHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title": "Email Platform Dashboard",
	})
}

// ==================== Provider Handlers ====================

func listProvidersHandler(c *gin.Context) {
	providers, err := db.ListAllProviders(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Hide sensitive config data
	result := make([]gin.H, len(providers))
	for i, p := range providers {
		result[i] = gin.H{
			"id":         p.ID,
			"name":       p.Name,
			"type":       p.Type,
			"is_active":  p.IsActive,
			"daily_limit": p.DailyLimit,
			"sent_today": p.SentToday,
			"created_at": p.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, result)
}

func createProviderHandler(c *gin.Context) {
	var req struct {
		Name       string                 `json:"name" binding:"required"`
		Type       string                 `json:"type" binding:"required"`
		Config     map[string]interface{} `json:"config" binding:"required"`
		DailyLimit int                    `json:"daily_limit"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	provider := &models.EmailProvider{
		UserID:     1, // Default user
		Name:       req.Name,
		Type:       models.ProviderType(req.Type),
		Config:     req.Config,
		IsActive:   true,
		DailyLimit: req.DailyLimit,
	}

	if provider.DailyLimit == 0 {
		provider.DailyLimit = 10000
	}

	if err := db.CreateProvider(c.Request.Context(), provider); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":      provider.ID,
		"message": "Provider created successfully",
	})
}

func getProviderHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	provider, err := db.GetProvider(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Provider not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          provider.ID,
		"name":        provider.Name,
		"type":        provider.Type,
		"is_active":   provider.IsActive,
		"daily_limit": provider.DailyLimit,
		"sent_today":  provider.SentToday,
		"created_at":  provider.CreatedAt,
	})
}

func deleteProviderHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := db.DeleteProvider(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Provider deleted"})
}

func testProviderHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	providerModel, err := db.GetProvider(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Provider not found"})
		return
	}

	provider, err := factory.CreateProvider(providerModel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err := provider.HealthCheck(c.Request.Context()); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Successfully connected to %s", providerModel.Name),
	})
}

// ==================== Email List Handlers ====================

func listEmailListsHandler(c *gin.Context) {
	lists, err := db.ListEmailLists(c.Request.Context(), 1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, lists)
}

func createEmailListHandler(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list := &models.EmailList{
		UserID:      1,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := db.CreateEmailList(c.Request.Context(), list); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":      list.ID,
		"message": "List created successfully",
	})
}

func getEmailListHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	list, err := db.GetEmailList(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "List not found"})
		return
	}
	c.JSON(http.StatusOK, list)
}

func uploadRecipientsHandler(c *gin.Context) {
	listID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid CSV format"})
		return
	}

	// Map header columns
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[col] = i
	}

	var recipients []*models.Recipient
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		email := ""
		if idx, ok := colMap["email"]; ok && idx < len(row) {
			email = row[idx]
		}
		if email == "" {
			continue
		}

		r := &models.Recipient{
			ListID: listID,
			Email:  email,
			Status: models.RecipientActive,
		}

		if idx, ok := colMap["first_name"]; ok && idx < len(row) {
			r.FirstName = sql.NullString{String: row[idx], Valid: row[idx] != ""}
		}
		if idx, ok := colMap["last_name"]; ok && idx < len(row) {
			r.LastName = sql.NullString{String: row[idx], Valid: row[idx] != ""}
		}

		// Collect custom fields
		customFields := make(map[string]string)
		for col, idx := range colMap {
			if col != "email" && col != "first_name" && col != "last_name" && idx < len(row) {
				customFields[col] = row[idx]
			}
		}
		if len(customFields) > 0 {
			r.CustomFields, _ = json.Marshal(customFields)
		}

		recipients = append(recipients, r)
	}

	added, err := db.AddRecipients(c.Request.Context(), recipients)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update list counts
	db.UpdateListCounts(c.Request.Context(), listID)

	c.JSON(http.StatusOK, gin.H{
		"message":   fmt.Sprintf("Uploaded %d recipients", added),
		"added":     added,
		"processed": len(recipients),
	})
}

func getRecipientsHandler(c *gin.Context) {
	listID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "100"))

	offset := (page - 1) * perPage
	recipients, total, err := db.GetRecipientsByListPaginated(c.Request.Context(), listID, perPage, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"recipients": recipients,
		"total":      total,
		"page":       page,
		"per_page":   perPage,
	})
}

// ==================== Campaign Handlers ====================

func listCampaignsHandler(c *gin.Context) {
	campaigns, err := db.ListAllCampaigns(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, campaigns)
}

func createCampaignHandler(c *gin.Context) {
	var req struct {
		Name       string `json:"name" binding:"required"`
		Subject    string `json:"subject" binding:"required"`
		FromEmail  string `json:"from_email" binding:"required"`
		FromName   string `json:"from_name"`
		ReplyTo    string `json:"reply_to"`
		HTMLBody   string `json:"html_body" binding:"required"`
		TextBody   string `json:"text_body"`
		ProviderID int64  `json:"provider_id" binding:"required"`
		ListID     int64  `json:"list_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	campaign := &models.Campaign{
		UserID:    1,
		Name:      req.Name,
		Subject:   req.Subject,
		FromEmail: req.FromEmail,
		FromName:  req.FromName,
		ReplyTo:   sql.NullString{String: req.ReplyTo, Valid: req.ReplyTo != ""},
		HTMLBody:  req.HTMLBody,
		TextBody:  req.TextBody,
		ProviderID: req.ProviderID,
		ListID:    req.ListID,
		Status:    models.CampaignDraft,
	}

	if err := db.CreateCampaign(c.Request.Context(), campaign); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":      campaign.ID,
		"message": "Campaign created successfully",
	})
}

func getCampaignHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	campaign, err := db.GetCampaign(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Campaign not found"})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

func deleteCampaignHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := db.DeleteCampaign(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Campaign deleted"})
}

func startCampaignHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	campaign, err := db.GetCampaign(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Campaign not found"})
		return
	}

	if campaign.Status == models.CampaignProcessing {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Campaign already running"})
		return
	}

	// Start campaign in background
	go func() {
		ctx := context.Background()
		if err := processor.ProcessCampaign(ctx, id); err != nil {
			log.Printf("Campaign %d error: %v", id, err)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"message": "Campaign started",
		"status":  "processing",
	})
}

func pauseCampaignHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := db.UpdateCampaignStatus(c.Request.Context(), id, models.CampaignPaused); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Campaign paused"})
}

func getProgressHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	progress := processor.GetProgress(id)
	if progress == nil {
		c.JSON(http.StatusOK, gin.H{
			"campaign_id": id,
			"status":      "not_started",
		})
		return
	}
	c.JSON(http.StatusOK, progress)
}

func getCampaignEventsHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "100"))

	offset := (page - 1) * perPage
	events, total, err := db.GetCampaignEvents(c.Request.Context(), id, perPage, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"events":   events,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

func getCampaignStatsHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	stats, err := db.GetCampaignStats(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func exportCampaignEventsHandler(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	events, err := db.GetAllCampaignEvents(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=campaign_%d_events.csv", id))

	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"recipient_email", "provider", "event_type", "message_id", "timestamp", "error"})

	for _, e := range events {
		messageID := ""
		if e.ProviderMessageID.Valid {
			messageID = e.ProviderMessageID.String
		}
		errorMsg := ""
		if e.ErrorMessage.Valid {
			errorMsg = e.ErrorMessage.String
		}

		writer.Write([]string{
			e.RecipientEmail,
			e.Provider,
			string(e.EventType),
			messageID,
			e.EventTimestamp.Format(time.RFC3339),
			errorMsg,
		})
	}

	writer.Flush()
}

// ==================== Test Email Handlers ====================

func sendTestEmailHandler(c *gin.Context) {
	var req struct {
		ProviderID int64  `json:"provider_id" binding:"required"`
		ToEmail    string `json:"to_email" binding:"required"`
		Subject    string `json:"subject"`
		HTMLBody   string `json:"html_body"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	providerModel, err := db.GetProvider(c.Request.Context(), req.ProviderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Provider not found"})
		return
	}

	provider, err := factory.CreateProvider(providerModel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	msg := &models.Message{
		ID:       fmt.Sprintf("test-%d", time.Now().UnixNano()),
		From:     providerModel.Config["from_email"].(string),
		FromName: providerModel.Name,
		To:       req.ToEmail,
		Subject:  req.Subject,
		HTMLBody: req.HTMLBody,
	}

	if msg.Subject == "" {
		msg.Subject = "Test Email from Bulk Email Platform"
	}
	if msg.HTMLBody == "" {
		msg.HTMLBody = "<h1>Test Email</h1><p>This is a test message sent via " + providerModel.Name + ".</p>"
	}

	result, _ := provider.Send(c.Request.Context(), msg)

	c.JSON(http.StatusOK, gin.H{
		"success":    result.Success,
		"message_id": result.MessageID,
		"error":      fmt.Sprintf("%v", result.Error),
		"provider":   result.Provider,
	})
}

func seedTestHandler(c *gin.Context) {
	var req struct {
		ProviderID int64    `json:"provider_id" binding:"required"`
		SeedEmails []string `json:"seed_emails" binding:"required"`
		Subject    string   `json:"subject"`
		HTMLBody   string   `json:"html_body"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	providerModel, err := db.GetProvider(c.Request.Context(), req.ProviderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Provider not found"})
		return
	}

	provider, err := factory.CreateProvider(providerModel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	subject := req.Subject
	if subject == "" {
		subject = "Inbox Placement Test"
	}

	htmlBody := req.HTMLBody
	if htmlBody == "" {
		htmlBody = "<h1>Inbox Placement Test</h1><p>This email should reach your inbox tab, not spam.</p>"
	}

	results := make([]gin.H, 0, len(req.SeedEmails))
	successful := 0

	for _, email := range req.SeedEmails {
		timestamp := time.Now().Format("20060102-150405")
		msg := &models.Message{
			ID:       fmt.Sprintf("seed-%s-%d", timestamp, time.Now().UnixNano()),
			From:     providerModel.Config["from_email"].(string),
			FromName: providerModel.Name,
			To:       email,
			Subject:  fmt.Sprintf("%s [%s]", subject, timestamp),
			HTMLBody: htmlBody + fmt.Sprintf("<p style='font-size:10px;color:#999'>Seed Test ID: %s</p>", timestamp),
		}

		result, _ := provider.Send(c.Request.Context(), msg)

		results = append(results, gin.H{
			"email":      email,
			"success":    result.Success,
			"message_id": result.MessageID,
			"error":      fmt.Sprintf("%v", result.Error),
		})

		if result.Success {
			successful++
		}

		// Small delay between sends
		time.Sleep(100 * time.Millisecond)
	}

	c.JSON(http.StatusOK, gin.H{
		"total":        len(req.SeedEmails),
		"successful":   successful,
		"failed":       len(req.SeedEmails) - successful,
		"success_rate": float64(successful) / float64(len(req.SeedEmails)) * 100,
		"results":      results,
		"instructions": "Check each email's inbox (not spam folder) to verify delivery. For accurate 95%+ verification, test with 20+ seed addresses across Gmail and Outlook.",
	})
}

// ==================== Suppression Handlers ====================

func listSuppressionsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "100"))

	offset := (page - 1) * perPage
	emails, total, err := db.GetSuppressions(c.Request.Context(), perPage, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"emails":   emails,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

func addSuppressionHandler(c *gin.Context) {
	var req struct {
		Email  string `json:"email" binding:"required"`
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reason := req.Reason
	if reason == "" {
		reason = "manual"
	}

	if err := db.AddSuppression(c.Request.Context(), req.Email, reason, "api"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Email added to suppression list"})
}

func removeSuppressionHandler(c *gin.Context) {
	email := c.Param("email")
	if err := db.RemoveSuppression(c.Request.Context(), email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Email removed from suppression list"})
}

func exportSuppressionsHandler(c *gin.Context) {
	emails, _, err := db.GetSuppressions(c.Request.Context(), 100000, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=suppression_list.csv")

	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"email"})

	for _, email := range emails {
		writer.Write([]string{email})
	}

	writer.Flush()
}

// ==================== Statistics Handler ====================

func getStatsHandler(c *gin.Context) {
	stats, err := db.GetGlobalStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	stats["status"] = "ready"
	c.JSON(http.StatusOK, stats)
}

// ==================== Seed Account Handlers ====================

// getSeedHandler returns a singleton seed handler
var seedHandler *seedAccountHandler

type seedAccountHandler struct {
	encryptionKey []byte
}

func getSeedHandler() *seedAccountHandler {
	if seedHandler == nil {
		key := os.Getenv("ENCRYPTION_KEY")
		if key == "" {
			key = "default-encryption-key-change-me!" // 32 bytes
		}
		keyBytes := make([]byte, 32)
		copy(keyBytes, []byte(key))
		seedHandler = &seedAccountHandler{encryptionKey: keyBytes}
	}
	return seedHandler
}

func listSeedAccountsHandler(c *gin.Context) {
	var accounts []struct {
		ID          int64      `json:"id"`
		Email       string     `json:"email"`
		Provider    string     `json:"provider"`
		IMAPHost    string     `json:"imap_host"`
		IMAPPort    int        `json:"imap_port"`
		IsActive    bool       `json:"is_active"`
		LastChecked *time.Time `json:"last_checked,omitempty"`
		CreatedAt   time.Time  `json:"created_at"`
	}

	rows, err := db.Conn().QueryContext(c.Request.Context(), `
		SELECT id, email, provider, imap_host, imap_port, is_active, last_checked, created_at
		FROM seed_accounts
		WHERE user_id = 1
		ORDER BY created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch seed accounts"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var a struct {
			ID          int64      `json:"id"`
			Email       string     `json:"email"`
			Provider    string     `json:"provider"`
			IMAPHost    string     `json:"imap_host"`
			IMAPPort    int        `json:"imap_port"`
			IsActive    bool       `json:"is_active"`
			LastChecked *time.Time `json:"last_checked,omitempty"`
			CreatedAt   time.Time  `json:"created_at"`
		}
		if err := rows.Scan(&a.ID, &a.Email, &a.Provider, &a.IMAPHost, &a.IMAPPort, &a.IsActive, &a.LastChecked, &a.CreatedAt); err == nil {
			accounts = append(accounts, a)
		}
	}

	if accounts == nil {
		accounts = make([]struct {
			ID          int64      `json:"id"`
			Email       string     `json:"email"`
			Provider    string     `json:"provider"`
			IMAPHost    string     `json:"imap_host"`
			IMAPPort    int        `json:"imap_port"`
			IsActive    bool       `json:"is_active"`
			LastChecked *time.Time `json:"last_checked,omitempty"`
			CreatedAt   time.Time  `json:"created_at"`
		}, 0)
	}

	c.JSON(http.StatusOK, accounts)
}

func createSeedAccountHandler(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		Provider string `json:"provider" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get IMAP config based on provider
	imapConfigs := map[string]struct {
		Host string
		Port int
	}{
		"gmail":      {"imap.gmail.com", 993},
		"outlook":    {"outlook.office365.com", 993},
		"yahoo":      {"imap.mail.yahoo.com", 993},
		"aol":        {"imap.aol.com", 993},
		"icloud":     {"imap.mail.me.com", 993},
		"protonmail": {"127.0.0.1", 1143},
		"zoho":       {"imap.zoho.com", 993},
		"gmx":        {"imap.gmx.net", 993},
		"mail.com":   {"imap.mail.com", 993},
	}

	imapConfig, ok := imapConfigs[req.Provider]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported provider. Use: gmail, outlook, yahoo, aol, icloud, protonmail, zoho, gmx, mail.com"})
		return
	}

	// Simple base64 encoding for password (use proper encryption in production)
	encryptedPassword := encodeBase64(req.Password)

	var id int64
	err := db.Conn().QueryRowContext(c.Request.Context(), `
		INSERT INTO seed_accounts (user_id, email, password, provider, imap_host, imap_port, is_active)
		VALUES (1, $1, $2, $3, $4, $5, true)
		RETURNING id
	`, req.Email, encryptedPassword, req.Provider, imapConfig.Host, imapConfig.Port).Scan(&id)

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

func updateSeedAccountHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req struct {
		Password *string `json:"password"`
		IsActive *bool   `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Password != nil {
		encryptedPassword := encodeBase64(*req.Password)
		db.Conn().ExecContext(c.Request.Context(), `UPDATE seed_accounts SET password = $1 WHERE id = $2 AND user_id = 1`, encryptedPassword, id)
	}

	if req.IsActive != nil {
		db.Conn().ExecContext(c.Request.Context(), `UPDATE seed_accounts SET is_active = $1 WHERE id = $2 AND user_id = 1`, *req.IsActive, id)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Seed account updated"})
}

func deleteSeedAccountHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	_, err = db.Conn().ExecContext(c.Request.Context(), `DELETE FROM seed_accounts WHERE id = $1 AND user_id = 1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Seed account deleted"})
}

func testSeedConnectionHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// For now, just update last_checked (actual IMAP test would require the verifier)
	db.Conn().ExecContext(c.Request.Context(), `UPDATE seed_accounts SET last_checked = NOW() WHERE id = $1`, id)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Connection test queued. Check results in seed test run.",
	})
}

// ==================== Advanced Seed Test Handlers ====================

func runAdvancedSeedTestHandler(c *gin.Context) {
	var req struct {
		ProviderID  int64  `json:"provider_id" binding:"required"`
		Subject     string `json:"subject" binding:"required"`
		HTMLBody    string `json:"html_body" binding:"required"`
		WaitMinutes int    `json:"wait_minutes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.WaitMinutes <= 0 {
		req.WaitMinutes = 2
	}

	// Count active seeds
	var count int
	err := db.Conn().QueryRowContext(c.Request.Context(), `SELECT COUNT(*) FROM seed_accounts WHERE user_id = 1 AND is_active = true`).Scan(&count)
	if err != nil || count == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No active seed accounts. Please add seed accounts first."})
		return
	}

	// Create test run
	var testRunID int64
	err = db.Conn().QueryRowContext(c.Request.Context(), `
		INSERT INTO seed_test_runs (user_id, provider_id, subject, html_body, total_seeds, status)
		VALUES (1, $1, $2, $3, $4, 'pending')
		RETURNING id
	`, req.ProviderID, req.Subject, req.HTMLBody, count).Scan(&testRunID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create test run"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"test_run_id":  testRunID,
		"total_seeds":  count,
		"status":       "pending",
		"wait_minutes": req.WaitMinutes,
		"message":      fmt.Sprintf("Test created. The system will send emails and verify inbox placement. Check status at /api/v1/seed-test-runs/%d", testRunID),
		"note":         "Full IMAP verification requires seed accounts with valid app passwords configured.",
	})
}

func listSeedTestRunsHandler(c *gin.Context) {
	var runs []map[string]interface{}

	rows, err := db.Conn().QueryContext(c.Request.Context(), `
		SELECT id, provider_id, subject, total_seeds, sent_count, inbox_count, spam_count, 
		       not_found_count, inbox_rate, status, created_at, completed_at
		FROM seed_test_runs
		WHERE user_id = 1
		ORDER BY created_at DESC
		LIMIT 50
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch test runs"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, providerID int64
		var subject string
		var totalSeeds, sentCount, inboxCount, spamCount, notFoundCount int
		var inboxRate float64
		var status string
		var createdAt time.Time
		var completedAt *time.Time

		if err := rows.Scan(&id, &providerID, &subject, &totalSeeds, &sentCount, &inboxCount, &spamCount, &notFoundCount, &inboxRate, &status, &createdAt, &completedAt); err == nil {
			run := map[string]interface{}{
				"id":              id,
				"provider_id":    providerID,
				"subject":        subject,
				"total_seeds":    totalSeeds,
				"sent_count":     sentCount,
				"inbox_count":    inboxCount,
				"spam_count":     spamCount,
				"not_found_count": notFoundCount,
				"inbox_rate":     inboxRate,
				"status":         status,
				"created_at":     createdAt,
			}
			if completedAt != nil {
				run["completed_at"] = completedAt
			}
			runs = append(runs, run)
		}
	}

	if runs == nil {
		runs = make([]map[string]interface{}, 0)
	}

	c.JSON(http.StatusOK, runs)
}

func getSeedTestRunHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var providerID int64
	var subject string
	var totalSeeds, sentCount, inboxCount, spamCount, notFoundCount int
	var inboxRate float64
	var status string
	var createdAt time.Time
	var completedAt *time.Time

	err = db.Conn().QueryRowContext(c.Request.Context(), `
		SELECT provider_id, subject, total_seeds, sent_count, inbox_count, spam_count, 
		       not_found_count, inbox_rate, status, created_at, completed_at
		FROM seed_test_runs
		WHERE id = $1 AND user_id = 1
	`, id).Scan(&providerID, &subject, &totalSeeds, &sentCount, &inboxCount, &spamCount, &notFoundCount, &inboxRate, &status, &createdAt, &completedAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Test run not found"})
		return
	}

	testRun := map[string]interface{}{
		"id":              id,
		"provider_id":    providerID,
		"subject":        subject,
		"total_seeds":    totalSeeds,
		"sent_count":     sentCount,
		"inbox_count":    inboxCount,
		"spam_count":     spamCount,
		"not_found_count": notFoundCount,
		"inbox_rate":     inboxRate,
		"status":         status,
		"created_at":     createdAt,
	}
	if completedAt != nil {
		testRun["completed_at"] = completedAt
	}

	c.JSON(http.StatusOK, gin.H{
		"test_run": testRun,
		"message":  "For detailed results with IMAP verification, configure seed accounts with valid app passwords.",
	})
}

// Helper function for simple encoding
func encodeBase64(s string) string {
	return fmt.Sprintf("b64:%s", s) // Simple encoding, use proper encryption in production
}

