-- Migration 002: Add global suppressions table and seed test tracking

-- Global suppressions table (not tied to user)
CREATE TABLE IF NOT EXISTS suppressions (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    reason VARCHAR(50) NOT NULL DEFAULT 'manual', -- bounce, complaint, unsubscribe, manual
    source VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_suppressions_email ON suppressions(email);

-- Seed test tracking
CREATE TABLE IF NOT EXISTS seed_tests (
    id BIGSERIAL PRIMARY KEY,
    provider_id BIGINT REFERENCES email_providers(id) ON DELETE SET NULL,
    subject VARCHAR(500),
    total_seeds INT DEFAULT 0,
    sent_count INT DEFAULT 0,
    inbox_count INT DEFAULT 0,
    spam_count INT DEFAULT 0,
    missing_count INT DEFAULT 0,
    inbox_rate DECIMAL(5,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS seed_test_results (
    id BIGSERIAL PRIMARY KEY,
    test_id BIGINT NOT NULL REFERENCES seed_tests(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    email_type VARCHAR(20), -- gmail, outlook, yahoo, other
    message_id VARCHAR(255),
    status VARCHAR(20) DEFAULT 'pending', -- sent, inbox, spam, missing, pending
    sent_at TIMESTAMP,
    checked_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_seed_results_test ON seed_test_results(test_id);

-- Daily provider reset function
CREATE OR REPLACE FUNCTION reset_provider_daily_counts()
RETURNS VOID AS $$
BEGIN
    UPDATE email_providers SET sent_today = 0 WHERE sent_today > 0;
END;
$$ LANGUAGE plpgsql;

-- Insert default admin user if not exists
INSERT INTO users (email, password_hash) 
VALUES ('admin@example.com', '$2a$12$defaulthashfortestingonly')
ON CONFLICT (email) DO NOTHING;

-- Add helpful comment
COMMENT ON TABLE suppressions IS 'Global email suppression list for bounces, complaints, and unsubscribes';
COMMENT ON TABLE seed_tests IS 'Track inbox placement seed tests for deliverability verification';
