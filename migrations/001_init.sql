-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    api_key VARCHAR(64) UNIQUE NOT NULL DEFAULT encode(gen_random_bytes(32), 'hex'),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_api_key ON users(api_key);

-- Email providers table
CREATE TABLE email_providers (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL, -- smtp, sendgrid, mailgun, ses, postmark
    config JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    is_verified BOOLEAN DEFAULT false,
    daily_limit INT DEFAULT 10000,
    sent_today INT DEFAULT 0,
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_providers_user ON email_providers(user_id);
CREATE INDEX idx_providers_type ON email_providers(type);
CREATE INDEX idx_providers_active ON email_providers(is_active);

-- Email lists table
CREATE TABLE email_lists (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    total_count INT DEFAULT 0,
    active_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_lists_user ON email_lists(user_id);

-- Recipients table
CREATE TABLE recipients (
    id BIGSERIAL PRIMARY KEY,
    list_id BIGINT NOT NULL REFERENCES email_lists(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    custom_fields JSONB,
    status VARCHAR(50) DEFAULT 'active', -- active, bounced, complained, unsubscribed
    is_bounced BOOLEAN DEFAULT false,
    is_complained BOOLEAN DEFAULT false,
    is_unsubscribed BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(list_id, email)
);

CREATE INDEX idx_recipients_list ON recipients(list_id);
CREATE INDEX idx_recipients_email ON recipients(email);
CREATE INDEX idx_recipients_status ON recipients(status);

-- Campaigns table
CREATE TABLE campaigns (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    subject VARCHAR(500) NOT NULL,
    from_email VARCHAR(255) NOT NULL,
    from_name VARCHAR(255),
    reply_to VARCHAR(255),
    html_body TEXT,
    text_body TEXT,
    provider_id BIGINT NOT NULL REFERENCES email_providers(id),
    list_id BIGINT NOT NULL REFERENCES email_lists(id),
    status VARCHAR(50) DEFAULT 'draft', -- draft, scheduled, processing, paused, completed, failed
    scheduled_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    total_recipients INT DEFAULT 0,
    sent_count INT DEFAULT 0,
    failed_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_campaigns_user ON campaigns(user_id);
CREATE INDEX idx_campaigns_status ON campaigns(status);
CREATE INDEX idx_campaigns_scheduled ON campaigns(scheduled_at);

-- Delivery events table
CREATE TABLE delivery_events (
    id BIGSERIAL PRIMARY KEY,
    campaign_id BIGINT NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    recipient_email VARCHAR(255) NOT NULL,
    provider VARCHAR(50) NOT NULL,
    provider_message_id VARCHAR(255),
    event_type VARCHAR(30) NOT NULL, -- sent, delivered, bounced, complained, opened, clicked, failed, deferred
    event_timestamp TIMESTAMP NOT NULL,
    raw_payload JSONB,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_events_campaign ON delivery_events(campaign_id);
CREATE INDEX idx_events_type ON delivery_events(event_type);
CREATE INDEX idx_events_email ON delivery_events(recipient_email);
CREATE INDEX idx_events_timestamp ON delivery_events(event_timestamp);
CREATE INDEX idx_events_provider_msg_id ON delivery_events(provider_message_id);

-- DNS records table
CREATE TABLE dns_records (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    domain VARCHAR(255) NOT NULL,
    record_type VARCHAR(10) NOT NULL, -- SPF, DKIM, DMARC
    record_name VARCHAR(255) NOT NULL,
    record_value TEXT NOT NULL,
    is_verified BOOLEAN DEFAULT false,
    verified_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_dns_user ON dns_records(user_id);
CREATE INDEX idx_dns_domain ON dns_records(domain);
CREATE INDEX idx_dns_verified ON dns_records(is_verified);

-- Suppression list table (bounces, complaints, unsubscribes)
CREATE TABLE suppression_list (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    reason VARCHAR(50) NOT NULL, -- hard_bounce, soft_bounce, complaint, unsubscribe
    source VARCHAR(50), -- campaign_id or 'manual'
    added_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, email)
);

CREATE INDEX idx_suppression_email ON suppression_list(email);
CREATE INDEX idx_suppression_user ON suppression_list(user_id);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply triggers to all tables with updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_providers_updated_at BEFORE UPDATE ON email_providers 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_lists_updated_at BEFORE UPDATE ON email_lists 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_recipients_updated_at BEFORE UPDATE ON recipients 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_campaigns_updated_at BEFORE UPDATE ON campaigns 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_dns_updated_at BEFORE UPDATE ON dns_records 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create view for campaign statistics
CREATE OR REPLACE VIEW campaign_stats AS
SELECT 
    c.id as campaign_id,
    c.name as campaign_name,
    c.status,
    c.total_recipients,
    c.sent_count,
    c.failed_count,
    COUNT(CASE WHEN de.event_type = 'sent' THEN 1 END) as total_sent,
    COUNT(CASE WHEN de.event_type = 'delivered' THEN 1 END) as delivered,
    COUNT(CASE WHEN de.event_type = 'bounced' THEN 1 END) as bounced,
    COUNT(CASE WHEN de.event_type = 'complained' THEN 1 END) as complained,
    COUNT(CASE WHEN de.event_type = 'opened' THEN 1 END) as opened,
    COUNT(CASE WHEN de.event_type = 'clicked' THEN 1 END) as clicked,
    COUNT(CASE WHEN de.event_type = 'failed' THEN 1 END) as failed,
    CASE 
        WHEN COUNT(CASE WHEN de.event_type = 'sent' THEN 1 END) > 0 
        THEN ROUND((COUNT(CASE WHEN de.event_type = 'delivered' THEN 1 END)::NUMERIC / 
                    COUNT(CASE WHEN de.event_type = 'sent' THEN 1 END)) * 100, 2)
        ELSE 0 
    END as delivery_rate,
    CASE 
        WHEN COUNT(CASE WHEN de.event_type = 'sent' THEN 1 END) > 0 
        THEN ROUND((COUNT(CASE WHEN de.event_type = 'bounced' THEN 1 END)::NUMERIC / 
                    COUNT(CASE WHEN de.event_type = 'sent' THEN 1 END)) * 100, 2)
        ELSE 0 
    END as bounce_rate,
    CASE 
        WHEN COUNT(CASE WHEN de.event_type = 'delivered' THEN 1 END) > 0 
        THEN ROUND((COUNT(CASE WHEN de.event_type = 'opened' THEN 1 END)::NUMERIC / 
                    COUNT(CASE WHEN de.event_type = 'delivered' THEN 1 END)) * 100, 2)
        ELSE 0 
    END as open_rate,
    CASE 
        WHEN COUNT(CASE WHEN de.event_type = 'opened' THEN 1 END) > 0 
        THEN ROUND((COUNT(CASE WHEN de.event_type = 'clicked' THEN 1 END)::NUMERIC / 
                    COUNT(CASE WHEN de.event_type = 'opened' THEN 1 END)) * 100, 2)
        ELSE 0 
    END as click_rate
FROM campaigns c
LEFT JOIN delivery_events de ON c.id = de.campaign_id
GROUP BY c.id, c.name, c.status, c.total_recipients, c.sent_count, c.failed_count;
