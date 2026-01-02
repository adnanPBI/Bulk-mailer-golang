-- Add seed accounts table for inbox verification
CREATE TABLE IF NOT EXISTS seed_accounts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL, -- Encrypted
    provider VARCHAR(50) NOT NULL, -- gmail, outlook, yahoo, etc.
    imap_host VARCHAR(255) NOT NULL,
    imap_port INTEGER NOT NULL DEFAULT 993,
    is_active BOOLEAN DEFAULT true,
    last_checked TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_seed_accounts_user ON seed_accounts(user_id);
CREATE INDEX idx_seed_accounts_provider ON seed_accounts(provider);
CREATE INDEX idx_seed_accounts_active ON seed_accounts(is_active);

-- Seed test runs table
CREATE TABLE IF NOT EXISTS seed_test_runs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider_id BIGINT NOT NULL REFERENCES email_providers(id) ON DELETE CASCADE,
    subject VARCHAR(500) NOT NULL,
    html_body TEXT NOT NULL,
    total_seeds INTEGER NOT NULL DEFAULT 0,
    sent_count INTEGER NOT NULL DEFAULT 0,
    inbox_count INTEGER NOT NULL DEFAULT 0,
    spam_count INTEGER NOT NULL DEFAULT 0,
    not_found_count INTEGER NOT NULL DEFAULT 0,
    inbox_rate DECIMAL(5,2) DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending', -- pending, sending, checking, completed, failed
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX idx_seed_test_runs_user ON seed_test_runs(user_id);
CREATE INDEX idx_seed_test_runs_provider ON seed_test_runs(provider_id);
CREATE INDEX idx_seed_test_runs_status ON seed_test_runs(status);

-- Individual seed test results
CREATE TABLE IF NOT EXISTS seed_test_results (
    id BIGSERIAL PRIMARY KEY,
    test_run_id BIGINT NOT NULL REFERENCES seed_test_runs(id) ON DELETE CASCADE,
    seed_account_id BIGINT NOT NULL REFERENCES seed_accounts(id) ON DELETE CASCADE,
    message_id VARCHAR(255),
    sent BOOLEAN DEFAULT false,
    found BOOLEAN DEFAULT false,
    in_inbox BOOLEAN DEFAULT false,
    in_spam BOOLEAN DEFAULT false,
    folder VARCHAR(100),
    error TEXT,
    checked_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_seed_test_results_run ON seed_test_results(test_run_id);
CREATE INDEX idx_seed_test_results_seed ON seed_test_results(seed_account_id);
CREATE INDEX idx_seed_test_results_inbox ON seed_test_results(in_inbox);
