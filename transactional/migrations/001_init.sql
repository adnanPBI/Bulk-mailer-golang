-- Transactional Email Platform Database Schema
-- SQLite3

-- Providers table
CREATE TABLE IF NOT EXISTS providers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL, -- postmark, smtp2go, ses, mailgun, smtp
    config TEXT NOT NULL, -- JSON configuration
    is_active BOOLEAN DEFAULT 1,
    daily_limit INTEGER DEFAULT 10000,
    sent_today INTEGER DEFAULT 0,
    last_reset_date DATE DEFAULT CURRENT_DATE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Campaigns table
CREATE TABLE IF NOT EXISTS campaigns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    subject TEXT NOT NULL,
    from_email TEXT NOT NULL,
    from_name TEXT NOT NULL,
    reply_to TEXT,
    html_body TEXT,
    text_body TEXT,
    provider_id INTEGER NOT NULL,
    status TEXT DEFAULT 'draft', -- draft, sending, completed, failed
    total_recipients INTEGER DEFAULT 0,
    sent_count INTEGER DEFAULT 0,
    delivered_count INTEGER DEFAULT 0,
    bounced_count INTEGER DEFAULT 0,
    failed_count INTEGER DEFAULT 0,
    started_at DATETIME,
    completed_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (provider_id) REFERENCES providers(id)
);

-- Recipients table  
CREATE TABLE IF NOT EXISTS recipients (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    campaign_id INTEGER NOT NULL,
    email TEXT NOT NULL,
    name TEXT,
    custom_data TEXT, -- JSON for field mapping
    status TEXT DEFAULT 'pending', -- pending, sent, delivered, bounced, failed
    provider_message_id TEXT,
    error_message TEXT,
    sent_at DATETIME,
    delivered_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE
);

-- Create index for faster lookups
CREATE INDEX IF NOT EXISTS idx_recipients_campaign ON recipients(campaign_id);
CREATE INDEX IF NOT EXISTS idx_recipients_status ON recipients(status);
CREATE INDEX IF NOT EXISTS idx_recipients_email ON recipients(email);
CREATE INDEX IF NOT EXISTS idx_campaigns_status ON campaigns(status);
CREATE INDEX IF NOT EXISTS idx_providers_active ON providers(is_active);

-- Delivery events table (for tracking opens, clicks, bounces)
CREATE TABLE IF NOT EXISTS events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    campaign_id INTEGER NOT NULL,
    recipient_id INTEGER NOT NULL,
    event_type TEXT NOT NULL, -- sent, delivered, bounced, opened, clicked, complained
    event_data TEXT, -- JSON additional data
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE,
    FOREIGN KEY (recipient_id) REFERENCES recipients(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_events_campaign ON events(campaign_id);
CREATE INDEX IF NOT EXISTS idx_events_type ON events(event_type);

-- Settings table (for app configuration)
CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Insert default settings
INSERT OR IGNORE INTO settings (key, value) VALUES ('version', '1.0.0');
INSERT OR IGNORE INTO settings (key, value) VALUES ('setup_completed', '0');

-- Triggers for updated_at
CREATE TRIGGER IF NOT EXISTS update_providers_timestamp 
AFTER UPDATE ON providers
BEGIN
    UPDATE providers SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_campaigns_timestamp
AFTER UPDATE ON campaigns  
BEGIN
    UPDATE campaigns SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS update_settings_timestamp
AFTER UPDATE ON settings
BEGIN
    UPDATE settings SET updated_at = CURRENT_TIMESTAMP WHERE key = NEW.key;
END;

-- View for campaign statistics
CREATE VIEW IF NOT EXISTS campaign_stats AS
SELECT 
    c.id,
    c.name,
    c.status,
    c.total_recipients,
    c.sent_count,
    c.delivered_count,
    c.bounced_count,
    c.failed_count,
    ROUND(CAST(c.delivered_count AS FLOAT) / NULLIF(c.sent_count, 0) * 100, 2) as delivery_rate,
    ROUND(CAST(c.bounced_count AS FLOAT) / NULLIF(c.sent_count, 0) * 100, 2) as bounce_rate,
    (SELECT COUNT(*) FROM events WHERE campaign_id = c.id AND event_type = 'opened') as opened_count,
    (SELECT COUNT(*) FROM events WHERE campaign_id = c.id AND event_type = 'clicked') as clicked_count,
    c.created_at,
    c.completed_at
FROM campaigns c;
