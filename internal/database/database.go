package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	
	"github.com/yourusername/bulk-email-platform/internal/config"
	"github.com/yourusername/bulk-email-platform/internal/models"
)

type DB struct {
	conn *sql.DB
}

func New(cfg *config.DatabaseConfig) (*DB, error) {
	conn, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	conn.SetMaxOpenConns(cfg.MaxOpenConns)
	conn.SetMaxIdleConns(cfg.MaxIdleConns)
	conn.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &DB{conn: conn}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) Conn() *sql.DB {
	return db.conn
}

// ==================== User Methods ====================

func (db *DB) CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error) {
	user := &models.User{}
	
	query := `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, api_key, is_active, created_at, updated_at
	`
	
	err := db.conn.QueryRowContext(ctx, query, email, passwordHash).Scan(
		&user.ID, &user.Email, &user.APIKey, &user.IsActive,
		&user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	
	return user, nil
}

func (db *DB) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user := &models.User{}
	
	query := `
		SELECT id, email, password_hash, api_key, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	
	err := db.conn.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.APIKey,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	
	return user, nil
}

func (db *DB) GetUserByAPIKey(ctx context.Context, apiKey string) (*models.User, error) {
	user := &models.User{}
	
	query := `
		SELECT id, email, password_hash, api_key, is_active, created_at, updated_at
		FROM users
		WHERE api_key = $1 AND is_active = true
	`
	
	err := db.conn.QueryRowContext(ctx, query, apiKey).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.APIKey,
		&user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, fmt.Errorf("get user by api key: %w", err)
	}
	
	return user, nil
}

// ==================== Provider Methods ====================

func (db *DB) CreateProvider(ctx context.Context, provider *models.EmailProvider) error {
	configJSON, err := json.Marshal(provider.Config)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	query := `
		INSERT INTO email_providers (user_id, name, type, config, is_active, daily_limit)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`

	return db.conn.QueryRowContext(ctx, query,
		provider.UserID,
		provider.Name,
		provider.Type,
		configJSON,
		provider.IsActive,
		provider.DailyLimit,
	).Scan(&provider.ID, &provider.CreatedAt, &provider.UpdatedAt)
}

func (db *DB) GetProvider(ctx context.Context, id int64) (*models.EmailProvider, error) {
	provider := &models.EmailProvider{}
	var configJSON []byte

	query := `
		SELECT id, user_id, name, type, config, is_active, is_verified, 
		       daily_limit, sent_today, last_used_at, created_at, updated_at
		FROM email_providers
		WHERE id = $1
	`

	err := db.conn.QueryRowContext(ctx, query, id).Scan(
		&provider.ID,
		&provider.UserID,
		&provider.Name,
		&provider.Type,
		&configJSON,
		&provider.IsActive,
		&provider.IsVerified,
		&provider.DailyLimit,
		&provider.SentToday,
		&provider.LastUsedAt,
		&provider.CreatedAt,
		&provider.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get provider: %w", err)
	}

	if err := json.Unmarshal(configJSON, &provider.Config); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return provider, nil
}

func (db *DB) ListProviders(ctx context.Context, userID int64) ([]*models.EmailProvider, error) {
	query := `
		SELECT id, user_id, name, type, config, is_active, is_verified,
		       daily_limit, sent_today, last_used_at, created_at, updated_at
		FROM email_providers
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.conn.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query providers: %w", err)
	}
	defer rows.Close()

	var providers []*models.EmailProvider
	for rows.Next() {
		p := &models.EmailProvider{}
		var configJSON []byte

		err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &p.Type, &configJSON,
			&p.IsActive, &p.IsVerified, &p.DailyLimit, &p.SentToday,
			&p.LastUsedAt, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan provider: %w", err)
		}

		if err := json.Unmarshal(configJSON, &p.Config); err != nil {
			return nil, fmt.Errorf("unmarshal config: %w", err)
		}

		providers = append(providers, p)
	}

	return providers, nil
}

func (db *DB) ListAllProviders(ctx context.Context) ([]*models.EmailProvider, error) {
	query := `
		SELECT id, user_id, name, type, config, is_active, is_verified,
		       daily_limit, sent_today, last_used_at, created_at, updated_at
		FROM email_providers
		WHERE is_active = true
		ORDER BY created_at DESC
	`

	rows, err := db.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query providers: %w", err)
	}
	defer rows.Close()

	var providers []*models.EmailProvider
	for rows.Next() {
		p := &models.EmailProvider{}
		var configJSON []byte

		err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &p.Type, &configJSON,
			&p.IsActive, &p.IsVerified, &p.DailyLimit, &p.SentToday,
			&p.LastUsedAt, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan provider: %w", err)
		}

		if err := json.Unmarshal(configJSON, &p.Config); err != nil {
			return nil, fmt.Errorf("unmarshal config: %w", err)
		}

		providers = append(providers, p)
	}

	return providers, nil
}

func (db *DB) DeleteProvider(ctx context.Context, id int64) error {
	query := `DELETE FROM email_providers WHERE id = $1`
	_, err := db.conn.ExecContext(ctx, query, id)
	return err
}

func (db *DB) IncrementProviderSent(ctx context.Context, id int64) error {
	query := `
		UPDATE email_providers 
		SET sent_today = sent_today + 1, last_used_at = NOW()
		WHERE id = $1
	`
	_, err := db.conn.ExecContext(ctx, query, id)
	return err
}

// ==================== Email List Methods ====================

func (db *DB) CreateEmailList(ctx context.Context, list *models.EmailList) error {
	query := `
		INSERT INTO email_lists (user_id, name, description)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	return db.conn.QueryRowContext(ctx, query,
		list.UserID,
		list.Name,
		list.Description,
	).Scan(&list.ID, &list.CreatedAt, &list.UpdatedAt)
}

func (db *DB) GetEmailList(ctx context.Context, id int64) (*models.EmailList, error) {
	list := &models.EmailList{}

	query := `
		SELECT id, user_id, name, description, total_count, active_count, created_at, updated_at
		FROM email_lists
		WHERE id = $1
	`

	err := db.conn.QueryRowContext(ctx, query, id).Scan(
		&list.ID, &list.UserID, &list.Name, &list.Description,
		&list.TotalCount, &list.ActiveCount, &list.CreatedAt, &list.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get list: %w", err)
	}

	return list, nil
}

func (db *DB) ListEmailLists(ctx context.Context, userID int64) ([]*models.EmailList, error) {
	query := `
		SELECT id, user_id, name, description, total_count, active_count, created_at, updated_at
		FROM email_lists
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.conn.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query lists: %w", err)
	}
	defer rows.Close()

	var lists []*models.EmailList
	for rows.Next() {
		l := &models.EmailList{}
		err := rows.Scan(
			&l.ID, &l.UserID, &l.Name, &l.Description,
			&l.TotalCount, &l.ActiveCount, &l.CreatedAt, &l.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan list: %w", err)
		}
		lists = append(lists, l)
	}

	return lists, nil
}

func (db *DB) UpdateListCounts(ctx context.Context, listID int64) error {
	query := `
		UPDATE email_lists SET
			total_count = (SELECT COUNT(*) FROM recipients WHERE list_id = $1),
			active_count = (SELECT COUNT(*) FROM recipients WHERE list_id = $1 AND status = 'active'),
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := db.conn.ExecContext(ctx, query, listID)
	return err
}

// ==================== Recipient Methods ====================

func (db *DB) AddRecipients(ctx context.Context, recipients []*models.Recipient) (int, error) {
	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO recipients (list_id, email, first_name, last_name, custom_fields, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (list_id, email) DO NOTHING
	`)
	if err != nil {
		return 0, fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	added := 0
	for _, r := range recipients {
		result, err := stmt.ExecContext(ctx,
			r.ListID,
			r.Email,
			r.FirstName,
			r.LastName,
			r.CustomFields,
			r.Status,
		)
		if err != nil {
			continue
		}
		if rows, _ := result.RowsAffected(); rows > 0 {
			added++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return added, nil
}

func (db *DB) GetCampaignRecipients(ctx context.Context, listID int64) ([]*models.Recipient, error) {
	query := `
		SELECT id, list_id, email, first_name, last_name, custom_fields, status,
		       is_bounced, is_complained, is_unsubscribed, created_at, updated_at
		FROM recipients
		WHERE list_id = $1 AND status = 'active' 
		      AND is_bounced = false AND is_complained = false AND is_unsubscribed = false
		ORDER BY id
	`

	rows, err := db.conn.QueryContext(ctx, query, listID)
	if err != nil {
		return nil, fmt.Errorf("query recipients: %w", err)
	}
	defer rows.Close()

	var recipients []*models.Recipient
	for rows.Next() {
		r := &models.Recipient{}
		err := rows.Scan(
			&r.ID, &r.ListID, &r.Email, &r.FirstName, &r.LastName,
			&r.CustomFields, &r.Status, &r.IsBounced, &r.IsComplained,
			&r.IsUnsubscribed, &r.CreatedAt, &r.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan recipient: %w", err)
		}
		recipients = append(recipients, r)
	}

	return recipients, nil
}

func (db *DB) GetRecipientsByListPaginated(ctx context.Context, listID int64, limit, offset int) ([]*models.Recipient, int, error) {
	var total int
	err := db.conn.QueryRowContext(ctx, 
		`SELECT COUNT(*) FROM recipients WHERE list_id = $1`, listID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, list_id, email, first_name, last_name, custom_fields, status,
		       is_bounced, is_complained, is_unsubscribed, created_at, updated_at
		FROM recipients
		WHERE list_id = $1
		ORDER BY id
		LIMIT $2 OFFSET $3
	`

	rows, err := db.conn.QueryContext(ctx, query, listID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var recipients []*models.Recipient
	for rows.Next() {
		r := &models.Recipient{}
		err := rows.Scan(
			&r.ID, &r.ListID, &r.Email, &r.FirstName, &r.LastName,
			&r.CustomFields, &r.Status, &r.IsBounced, &r.IsComplained,
			&r.IsUnsubscribed, &r.CreatedAt, &r.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		recipients = append(recipients, r)
	}

	return recipients, total, nil
}

// ==================== Campaign Methods ====================

func (db *DB) CreateCampaign(ctx context.Context, campaign *models.Campaign) error {
	query := `
		INSERT INTO campaigns (user_id, name, subject, from_email, from_name, reply_to,
		                       html_body, text_body, provider_id, list_id, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`

	return db.conn.QueryRowContext(ctx, query,
		campaign.UserID,
		campaign.Name,
		campaign.Subject,
		campaign.FromEmail,
		campaign.FromName,
		campaign.ReplyTo,
		campaign.HTMLBody,
		campaign.TextBody,
		campaign.ProviderID,
		campaign.ListID,
		campaign.Status,
	).Scan(&campaign.ID, &campaign.CreatedAt, &campaign.UpdatedAt)
}

func (db *DB) GetCampaign(ctx context.Context, id int64) (*models.Campaign, error) {
	campaign := &models.Campaign{}

	query := `
		SELECT id, user_id, name, subject, from_email, from_name, reply_to,
		       html_body, text_body, provider_id, list_id, status,
		       scheduled_at, started_at, completed_at,
		       total_recipients, sent_count, failed_count,
		       created_at, updated_at
		FROM campaigns
		WHERE id = $1
	`

	err := db.conn.QueryRowContext(ctx, query, id).Scan(
		&campaign.ID,
		&campaign.UserID,
		&campaign.Name,
		&campaign.Subject,
		&campaign.FromEmail,
		&campaign.FromName,
		&campaign.ReplyTo,
		&campaign.HTMLBody,
		&campaign.TextBody,
		&campaign.ProviderID,
		&campaign.ListID,
		&campaign.Status,
		&campaign.ScheduledAt,
		&campaign.StartedAt,
		&campaign.CompletedAt,
		&campaign.TotalRecipients,
		&campaign.SentCount,
		&campaign.FailedCount,
		&campaign.CreatedAt,
		&campaign.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get campaign: %w", err)
	}

	return campaign, nil
}

func (db *DB) ListCampaigns(ctx context.Context, userID int64) ([]*models.Campaign, error) {
	query := `
		SELECT id, user_id, name, subject, from_email, from_name, reply_to,
		       html_body, text_body, provider_id, list_id, status,
		       scheduled_at, started_at, completed_at,
		       total_recipients, sent_count, failed_count,
		       created_at, updated_at
		FROM campaigns
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.conn.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []*models.Campaign
	for rows.Next() {
		c := &models.Campaign{}
		err := rows.Scan(
			&c.ID, &c.UserID, &c.Name, &c.Subject, &c.FromEmail, &c.FromName, &c.ReplyTo,
			&c.HTMLBody, &c.TextBody, &c.ProviderID, &c.ListID, &c.Status,
			&c.ScheduledAt, &c.StartedAt, &c.CompletedAt,
			&c.TotalRecipients, &c.SentCount, &c.FailedCount,
			&c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		campaigns = append(campaigns, c)
	}

	return campaigns, nil
}

func (db *DB) ListAllCampaigns(ctx context.Context) ([]*models.Campaign, error) {
	query := `
		SELECT id, user_id, name, subject, from_email, from_name, reply_to,
		       html_body, text_body, provider_id, list_id, status,
		       scheduled_at, started_at, completed_at,
		       total_recipients, sent_count, failed_count,
		       created_at, updated_at
		FROM campaigns
		ORDER BY created_at DESC
	`

	rows, err := db.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []*models.Campaign
	for rows.Next() {
		c := &models.Campaign{}
		err := rows.Scan(
			&c.ID, &c.UserID, &c.Name, &c.Subject, &c.FromEmail, &c.FromName, &c.ReplyTo,
			&c.HTMLBody, &c.TextBody, &c.ProviderID, &c.ListID, &c.Status,
			&c.ScheduledAt, &c.StartedAt, &c.CompletedAt,
			&c.TotalRecipients, &c.SentCount, &c.FailedCount,
			&c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		campaigns = append(campaigns, c)
	}

	return campaigns, nil
}

func (db *DB) UpdateCampaignStatus(ctx context.Context, id int64, status models.CampaignStatus) error {
	query := `UPDATE campaigns SET status = $1, updated_at = NOW() WHERE id = $2`
	_, err := db.conn.ExecContext(ctx, query, status, id)
	return err
}

func (db *DB) SetCampaignStartTime(ctx context.Context, id int64, t time.Time) error {
	query := `UPDATE campaigns SET started_at = $1, updated_at = NOW() WHERE id = $2`
	_, err := db.conn.ExecContext(ctx, query, t, id)
	return err
}

func (db *DB) SetCampaignCompletedTime(ctx context.Context, id int64, t time.Time) error {
	query := `UPDATE campaigns SET completed_at = $1, updated_at = NOW() WHERE id = $2`
	_, err := db.conn.ExecContext(ctx, query, t, id)
	return err
}

func (db *DB) UpdateCampaignTotalRecipients(ctx context.Context, id int64, count int) error {
	query := `UPDATE campaigns SET total_recipients = $1, updated_at = NOW() WHERE id = $2`
	_, err := db.conn.ExecContext(ctx, query, count, id)
	return err
}

func (db *DB) IncrementCampaignSent(ctx context.Context, id int64) error {
	query := `UPDATE campaigns SET sent_count = sent_count + 1, updated_at = NOW() WHERE id = $2`
	_, err := db.conn.ExecContext(ctx, query, id)
	return err
}

func (db *DB) IncrementCampaignFailed(ctx context.Context, id int64) error {
	query := `UPDATE campaigns SET failed_count = failed_count + 1, updated_at = NOW() WHERE id = $2`
	_, err := db.conn.ExecContext(ctx, query, id)
	return err
}

func (db *DB) DeleteCampaign(ctx context.Context, id int64) error {
	query := `DELETE FROM campaigns WHERE id = $1`
	_, err := db.conn.ExecContext(ctx, query, id)
	return err
}

// ==================== Delivery Event Methods ====================

func (db *DB) InsertEvent(ctx context.Context, event *models.DeliveryEvent) error {
	query := `
		INSERT INTO delivery_events (campaign_id, recipient_email, provider, 
		                             provider_message_id, event_type, event_timestamp,
		                             raw_payload, error_message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`

	return db.conn.QueryRowContext(ctx, query,
		event.CampaignID,
		event.RecipientEmail,
		event.Provider,
		event.ProviderMessageID,
		event.EventType,
		event.EventTimestamp,
		event.RawPayload,
		event.ErrorMessage,
	).Scan(&event.ID, &event.CreatedAt)
}

func (db *DB) BulkInsertEvents(ctx context.Context, events []*models.DeliveryEvent) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO delivery_events (campaign_id, recipient_email, provider, 
		                             provider_message_id, event_type, event_timestamp,
		                             raw_payload, error_message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	for _, event := range events {
		_, err := stmt.ExecContext(ctx,
			event.CampaignID,
			event.RecipientEmail,
			event.Provider,
			event.ProviderMessageID,
			event.EventType,
			event.EventTimestamp,
			event.RawPayload,
			event.ErrorMessage,
		)
		if err != nil {
			return fmt.Errorf("insert event: %w", err)
		}
	}

	return tx.Commit()
}

func (db *DB) GetCampaignEvents(ctx context.Context, campaignID int64, limit, offset int) ([]*models.DeliveryEvent, int, error) {
	var total int
	err := db.conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM delivery_events WHERE campaign_id = $1`, campaignID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, campaign_id, recipient_email, provider, provider_message_id,
		       event_type, event_timestamp, raw_payload, error_message, created_at
		FROM delivery_events
		WHERE campaign_id = $1
		ORDER BY event_timestamp DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := db.conn.QueryContext(ctx, query, campaignID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var events []*models.DeliveryEvent
	for rows.Next() {
		e := &models.DeliveryEvent{}
		err := rows.Scan(
			&e.ID, &e.CampaignID, &e.RecipientEmail, &e.Provider, &e.ProviderMessageID,
			&e.EventType, &e.EventTimestamp, &e.RawPayload, &e.ErrorMessage, &e.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, e)
	}

	return events, total, nil
}

func (db *DB) GetAllCampaignEvents(ctx context.Context, campaignID int64) ([]*models.DeliveryEvent, error) {
	query := `
		SELECT id, campaign_id, recipient_email, provider, provider_message_id,
		       event_type, event_timestamp, raw_payload, error_message, created_at
		FROM delivery_events
		WHERE campaign_id = $1
		ORDER BY event_timestamp
	`

	rows, err := db.conn.QueryContext(ctx, query, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.DeliveryEvent
	for rows.Next() {
		e := &models.DeliveryEvent{}
		err := rows.Scan(
			&e.ID, &e.CampaignID, &e.RecipientEmail, &e.Provider, &e.ProviderMessageID,
			&e.EventType, &e.EventTimestamp, &e.RawPayload, &e.ErrorMessage, &e.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, nil
}

func (db *DB) GetCampaignStats(ctx context.Context, campaignID int64) (*models.CampaignStats, error) {
	stats := &models.CampaignStats{CampaignID: campaignID}

	query := `
		SELECT 
			COUNT(*) FILTER (WHERE event_type = 'sent') as sent,
			COUNT(*) FILTER (WHERE event_type = 'delivered') as delivered,
			COUNT(*) FILTER (WHERE event_type = 'bounced') as bounced,
			COUNT(*) FILTER (WHERE event_type = 'complained') as complained,
			COUNT(*) FILTER (WHERE event_type = 'opened') as opened,
			COUNT(*) FILTER (WHERE event_type = 'clicked') as clicked,
			COUNT(*) FILTER (WHERE event_type = 'failed') as failed
		FROM delivery_events
		WHERE campaign_id = $1
	`

	err := db.conn.QueryRowContext(ctx, query, campaignID).Scan(
		&stats.TotalSent,
		&stats.Delivered,
		&stats.Bounced,
		&stats.Complained,
		&stats.Opened,
		&stats.Clicked,
		&stats.Failed,
	)

	if err != nil {
		return nil, err
	}

	// Calculate rates
	if stats.TotalSent > 0 {
		stats.DeliveryRate = float64(stats.Delivered) / float64(stats.TotalSent) * 100
		stats.BounceRate = float64(stats.Bounced) / float64(stats.TotalSent) * 100
		stats.OpenRate = float64(stats.Opened) / float64(stats.TotalSent) * 100
		stats.ClickRate = float64(stats.Clicked) / float64(stats.TotalSent) * 100
		stats.ComplaintRate = float64(stats.Complained) / float64(stats.TotalSent) * 100
	}

	return stats, nil
}

// ==================== Suppression Methods ====================

func (db *DB) AddSuppression(ctx context.Context, email, reason, source string) error {
	query := `
		INSERT INTO suppressions (email, reason, source)
		VALUES (LOWER($1), $2, $3)
		ON CONFLICT (email) DO UPDATE SET reason = $2, source = $3
	`
	_, err := db.conn.ExecContext(ctx, query, email, reason, source)
	return err
}

func (db *DB) IsEmailSuppressed(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM suppressions WHERE email = LOWER($1))`
	err := db.conn.QueryRowContext(ctx, query, email).Scan(&exists)
	return exists, err
}

func (db *DB) GetSuppressions(ctx context.Context, limit, offset int) ([]string, int, error) {
	var total int
	err := db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM suppressions`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT email FROM suppressions ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := db.conn.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, 0, err
		}
		emails = append(emails, email)
	}

	return emails, total, nil
}

func (db *DB) RemoveSuppression(ctx context.Context, email string) error {
	query := `DELETE FROM suppressions WHERE email = LOWER($1)`
	_, err := db.conn.ExecContext(ctx, query, email)
	return err
}

// ==================== Statistics ====================

func (db *DB) GetGlobalStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total campaigns
	var totalCampaigns int
	db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns`).Scan(&totalCampaigns)
	stats["total_campaigns"] = totalCampaigns

	// Total providers
	var totalProviders int
	db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_providers WHERE is_active = true`).Scan(&totalProviders)
	stats["total_providers"] = totalProviders

	// Total emails sent
	var totalSent int
	db.conn.QueryRowContext(ctx, `SELECT COALESCE(SUM(sent_count), 0) FROM campaigns`).Scan(&totalSent)
	stats["total_sent"] = totalSent

	// Total lists
	var totalLists int
	db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM email_lists`).Scan(&totalLists)
	stats["total_lists"] = totalLists

	// Active campaigns
	var activeCampaigns int
	db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE status = 'processing'`).Scan(&activeCampaigns)
	stats["active_campaigns"] = activeCampaigns

	// Suppressions
	var suppressions int
	db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM suppressions`).Scan(&suppressions)
	stats["suppressions"] = suppressions

	return stats, nil
}
