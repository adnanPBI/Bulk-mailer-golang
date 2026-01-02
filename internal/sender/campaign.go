package sender

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/yourusername/bulk-email-platform/internal/database"
	"github.com/yourusername/bulk-email-platform/internal/models"
	"github.com/yourusername/bulk-email-platform/internal/providers"
)

// CampaignProcessor handles campaign sending with batch processing
type CampaignProcessor struct {
	db          *database.DB
	factory     *providers.Factory
	eventWriter *EventWriter
	workerCount int
	rateLimit   int
	mu          sync.RWMutex
	progress    map[int64]*CampaignProgress
}

// CampaignProgress tracks real-time campaign progress
type CampaignProgress struct {
	CampaignID   int64     `json:"campaign_id"`
	Total        int       `json:"total"`
	Sent         int32     `json:"sent"`
	Failed       int32     `json:"failed"`
	Rate         float64   `json:"rate"`         // emails per second
	ETA          string    `json:"eta"`
	Status       string    `json:"status"`
	StartTime    time.Time `json:"start_time"`
}

// NewCampaignProcessor creates a new campaign processor
func NewCampaignProcessor(db *database.DB, factory *providers.Factory, workerCount int) *CampaignProcessor {
	return &CampaignProcessor{
		db:          db,
		factory:     factory,
		eventWriter: NewEventWriter(db, 100, 5*time.Second),
		workerCount: workerCount,
		rateLimit:   100, // 100 emails/sec default
		progress:    make(map[int64]*CampaignProgress),
	}
}

// ProcessCampaign sends all emails for a campaign
func (cp *CampaignProcessor) ProcessCampaign(ctx context.Context, campaignID int64) error {
	// Get campaign
	campaign, err := cp.db.GetCampaign(ctx, campaignID)
	if err != nil {
		return fmt.Errorf("get campaign: %w", err)
	}

	// Get provider
	providerModel, err := cp.db.GetProvider(ctx, campaign.ProviderID)
	if err != nil {
		return fmt.Errorf("get provider: %w", err)
	}

	provider, err := cp.factory.GetOrCreate(providerModel)
	if err != nil {
		return fmt.Errorf("create provider: %w", err)
	}

	// Get recipients
	recipients, err := cp.db.GetCampaignRecipients(ctx, campaign.ListID)
	if err != nil {
		return fmt.Errorf("get recipients: %w", err)
	}

	if len(recipients) == 0 {
		return fmt.Errorf("no active recipients in list")
	}

	// Update campaign status
	cp.db.UpdateCampaignStatus(ctx, campaignID, models.CampaignProcessing)
	cp.db.UpdateCampaignTotalRecipients(ctx, campaignID, len(recipients))
	cp.db.SetCampaignStartTime(ctx, campaignID, time.Now())

	// Initialize progress tracking
	progress := &CampaignProgress{
		CampaignID: campaignID,
		Total:      len(recipients),
		Status:     "processing",
		StartTime:  time.Now(),
	}
	cp.mu.Lock()
	cp.progress[campaignID] = progress
	cp.mu.Unlock()

	// Start event writer
	cp.eventWriter.Start()

	// Create job channel
	jobs := make(chan *models.Recipient, 1000)
	results := make(chan *models.SendResult, 1000)
	done := make(chan bool)

	// Start workers
	for i := 0; i < cp.workerCount; i++ {
		go cp.worker(ctx, campaign, provider, providerModel.Name, jobs, results)
	}

	// Collect results
	go func() {
		for result := range results {
			if result.Success {
				atomic.AddInt32(&progress.Sent, 1)
				cp.db.IncrementCampaignSent(ctx, campaignID)
			} else {
				atomic.AddInt32(&progress.Failed, 1)
				cp.db.IncrementCampaignFailed(ctx, campaignID)
			}

			// Update rate calculation
			elapsed := time.Since(progress.StartTime).Seconds()
			if elapsed > 0 {
				progress.Rate = float64(atomic.LoadInt32(&progress.Sent)) / elapsed
				remaining := progress.Total - int(atomic.LoadInt32(&progress.Sent)) - int(atomic.LoadInt32(&progress.Failed))
				if progress.Rate > 0 {
					etaSecs := float64(remaining) / progress.Rate
					progress.ETA = formatDuration(time.Duration(etaSecs) * time.Second)
				}
			}
		}
		done <- true
	}()

	// Enqueue all recipients
	rateInterval := time.Second / time.Duration(provider.GetRateLimit())
	ticker := time.NewTicker(rateInterval)
	defer ticker.Stop()

	for _, recipient := range recipients {
		select {
		case <-ctx.Done():
			close(jobs)
			<-done
			cp.db.UpdateCampaignStatus(ctx, campaignID, models.CampaignPaused)
			progress.Status = "paused"
			return ctx.Err()
		case <-ticker.C:
			jobs <- recipient
		}
	}

	close(jobs)
	<-done

	// Flush remaining events
	cp.eventWriter.Stop()

	// Update campaign completion
	cp.db.SetCampaignCompletedTime(ctx, campaignID, time.Now())
	cp.db.UpdateCampaignStatus(ctx, campaignID, models.CampaignCompleted)
	progress.Status = "completed"

	log.Printf("Campaign %d completed: %d sent, %d failed", 
		campaignID, atomic.LoadInt32(&progress.Sent), atomic.LoadInt32(&progress.Failed))

	return nil
}

// worker processes send jobs
func (cp *CampaignProcessor) worker(
	ctx context.Context,
	campaign *models.Campaign,
	provider providers.Provider,
	providerName string,
	jobs <-chan *models.Recipient,
	results chan<- *models.SendResult,
) {
	for recipient := range jobs {
		// Build message
		msg := cp.buildMessage(campaign, recipient)

		// Send
		result, err := provider.Send(ctx, msg)
		if err != nil {
			result = &models.SendResult{
				Success:   false,
				Error:     err,
				Provider:  providerName,
				Timestamp: time.Now(),
			}
		}

		// Create event
		event := &models.DeliveryEvent{
			CampaignID:     campaign.ID,
			RecipientEmail: recipient.Email,
			Provider:       providerName,
			EventTimestamp: time.Now(),
		}

		if result.Success {
			event.EventType = models.EventSent
			event.ProviderMessageID = sql.NullString{String: result.MessageID, Valid: result.MessageID != ""}
		} else {
			event.EventType = models.EventFailed
			if result.Error != nil {
				event.ErrorMessage = sql.NullString{String: result.Error.Error(), Valid: true}
			}
		}

		// Queue event for bulk insert
		cp.eventWriter.Write(event)

		results <- result
	}
}

// buildMessage creates a Message from campaign and recipient
func (cp *CampaignProcessor) buildMessage(campaign *models.Campaign, recipient *models.Recipient) *models.Message {
	msg := &models.Message{
		ID:       uuid.New().String(),
		From:     campaign.FromEmail,
		FromName: campaign.FromName,
		To:       recipient.Email,
		Subject:  campaign.Subject,
		HTMLBody: campaign.HTMLBody,
		TextBody: campaign.TextBody,
		Headers:  make(map[string]string),
	}

	if recipient.FirstName.Valid {
		msg.ToName = recipient.FirstName.String
		if recipient.LastName.Valid {
			msg.ToName += " " + recipient.LastName.String
		}
	}

	if campaign.ReplyTo.Valid {
		msg.ReplyTo = campaign.ReplyTo.String
	}

	// Personalization
	msg.Subject = cp.personalize(msg.Subject, recipient)
	msg.HTMLBody = cp.personalize(msg.HTMLBody, recipient)
	msg.TextBody = cp.personalize(msg.TextBody, recipient)

	return msg
}

// personalize replaces {{field}} placeholders
func (cp *CampaignProcessor) personalize(content string, recipient *models.Recipient) string {
	result := content

	// Basic fields
	result = strings.ReplaceAll(result, "{{email}}", recipient.Email)
	if recipient.FirstName.Valid {
		result = strings.ReplaceAll(result, "{{first_name}}", recipient.FirstName.String)
	}
	if recipient.LastName.Valid {
		result = strings.ReplaceAll(result, "{{last_name}}", recipient.LastName.String)
	}

	// Custom fields
	if len(recipient.CustomFields) > 0 {
		var customFields map[string]interface{}
		if err := json.Unmarshal(recipient.CustomFields, &customFields); err == nil {
			for key, value := range customFields {
				placeholder := fmt.Sprintf("{{%s}}", key)
				result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", value))
			}
		}
	}

	// Clean up any remaining placeholders
	re := regexp.MustCompile(`\{\{[^}]+\}\}`)
	result = re.ReplaceAllString(result, "")

	return result
}

// GetProgress returns current progress for a campaign
func (cp *CampaignProcessor) GetProgress(campaignID int64) *CampaignProgress {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.progress[campaignID]
}

// formatDuration formats duration as human-readable string
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	} else if d < time.Hour {
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
}

// EventWriter batches delivery events for efficient database writes
type EventWriter struct {
	db          *database.DB
	events      []*models.DeliveryEvent
	mu          sync.Mutex
	batchSize   int
	flushPeriod time.Duration
	done        chan bool
	ticker      *time.Ticker
}

// NewEventWriter creates a new event writer with batching
func NewEventWriter(db *database.DB, batchSize int, flushPeriod time.Duration) *EventWriter {
	return &EventWriter{
		db:          db,
		events:      make([]*models.DeliveryEvent, 0, batchSize),
		batchSize:   batchSize,
		flushPeriod: flushPeriod,
		done:        make(chan bool),
	}
}

// Start begins the event writer
func (ew *EventWriter) Start() {
	ew.ticker = time.NewTicker(ew.flushPeriod)
	go func() {
		for {
			select {
			case <-ew.ticker.C:
				ew.Flush()
			case <-ew.done:
				ew.Flush()
				return
			}
		}
	}()
}

// Stop stops the event writer and flushes remaining events
func (ew *EventWriter) Stop() {
	ew.ticker.Stop()
	ew.done <- true
}

// Write adds an event to the batch
func (ew *EventWriter) Write(event *models.DeliveryEvent) {
	ew.mu.Lock()
	defer ew.mu.Unlock()

	ew.events = append(ew.events, event)

	if len(ew.events) >= ew.batchSize {
		ew.flushLocked()
	}
}

// Flush writes all pending events to database
func (ew *EventWriter) Flush() {
	ew.mu.Lock()
	defer ew.mu.Unlock()
	ew.flushLocked()
}

func (ew *EventWriter) flushLocked() {
	if len(ew.events) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := ew.db.BulkInsertEvents(ctx, ew.events); err != nil {
		log.Printf("Error flushing events: %v", err)
		return
	}

	ew.events = ew.events[:0]
}
