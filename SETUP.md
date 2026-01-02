# 🚀 Complete Setup Guide - Bulk Email Platform

This guide will walk you through setting up the entire bulk email platform from scratch, including the backend API, frontend dashboard, database, and all required configurations.

---

## 📋 Table of Contents

1. [Prerequisites](#prerequisites)
2. [Quick Start (Docker)](#quick-start-docker)
3. [Manual Setup (Development)](#manual-setup-development)
4. [Configuration](#configuration)
5. [First-Time Setup](#first-time-setup)
6. [Adding Email Providers](#adding-email-providers)
7. [Setting Up Seed Accounts](#setting-up-seed-accounts)
8. [Running Your First Campaign](#running-your-first-campaign)
9. [Troubleshooting](#troubleshooting)
10. [Production Deployment](#production-deployment)

---

## 📦 Prerequisites

### Required Software

| Software | Version | Download |
|----------|---------|----------|
| **Docker Desktop** | 4.0+ | https://www.docker.com/products/docker-desktop |
| **Git** | 2.30+ | https://git-scm.com/downloads |

### Optional (for development)

| Software | Version | Download |
|----------|---------|----------|
| **Go** | 1.22+ | https://go.dev/dl/ |
| **PostgreSQL** | 16+ | https://www.postgresql.org/download/ |
| **Redis** | 7+ | https://redis.io/download |
| **Node.js** | 18+ | https://nodejs.org/ (for frontend dev) |

### System Requirements

- **RAM**: 4GB minimum, 8GB recommended
- **Disk**: 2GB free space
- **OS**: Windows 10/11, macOS 10.15+, or Linux

---

## 🐳 Quick Start (Docker)

The fastest way to get started. This will set up everything automatically.

### Step 1: Clone or Navigate to Project

```bash
cd "F:\Claude files\bulk-email-platform"
```

### Step 2: Start All Services

```bash
docker-compose up -d
```

This starts:
- **PostgreSQL** (port 5432) - Database
- **Redis** (port 6379) - Queue/Cache
- **Go API** (port 8080) - Backend + Frontend

### Step 3: Wait for Health Checks

```bash
# Check all services are running
docker-compose ps

# Expected output:
# NAME             STATUS              PORTS
# email-api        Up (healthy)        0.0.0.0:8080->8080/tcp
# email-postgres   Up (healthy)        0.0.0.0:5432->5432/tcp
# email-redis      Up (healthy)        0.0.0.0:6379->6379/tcp
```

### Step 4: Access the Platform

- **Dashboard**: http://localhost:8080
- **API Health**: http://localhost:8080/health
- **API Base**: http://localhost:8080/api/v1

### Step 5: Verify Installation

```bash
# Test API
curl http://localhost:8080/health

# Expected response:
# {"database":"connected","status":"healthy","time":"...","version":"2.0.0"}
```

**🎉 You're done! Skip to [First-Time Setup](#first-time-setup)**

---

## 🔧 Manual Setup (Development)

For developers who want to run without Docker.

### Step 1: Install Go

```bash
# Windows (with Chocolatey)
choco install golang

# macOS
brew install go

# Verify installation
go version
# Expected: go version go1.22.x ...
```

### Step 2: Install PostgreSQL

```bash
# Windows (with Chocolatey)
choco install postgresql

# macOS
brew install postgresql@16
brew services start postgresql@16

# Create database
psql -U postgres
CREATE DATABASE bulk_email;
\q
```

### Step 3: Install Redis

```bash
# Windows (with Chocolatey)
choco install redis-64

# macOS
brew install redis
brew services start redis

# Verify
redis-cli ping
# Expected: PONG
```

### Step 4: Configure Environment

Create a `.env` file in the project root:

```bash
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=bulk_email
DB_SSLMODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# Email Settings
EMAIL_MAX_WORKERS=50
EMAIL_RATE_LIMIT_PER_MIN=1000
EMAIL_RETRY_ATTEMPTS=3

# Security (change in production!)
JWT_SECRET=your-secret-key-change-me
ENCRYPTION_KEY=32-character-encryption-key-here
```

### Step 5: Run Database Migrations

```bash
# Connect to PostgreSQL and run migrations
psql -U postgres -d bulk_email -f migrations/001_init.sql
psql -U postgres -d bulk_email -f migrations/002_suppressions.sql
psql -U postgres -d bulk_email -f migrations/003_seed_verification.sql
```

### Step 6: Install Go Dependencies

```bash
cd "F:\Claude files\bulk-email-platform"
go mod download
go mod tidy
```

### Step 7: Run the Application

```bash
go run ./cmd/api
```

**Expected output:**
```
🚀 Starting API server on 0.0.0.0:8080
📊 Dashboard: http://localhost:8080
🔧 API: http://localhost:8080/api/v1
```

---

## ⚙️ Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8080 | API server port |
| `SERVER_HOST` | 0.0.0.0 | Server bind address |
| `DB_HOST` | postgres | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | Database user |
| `DB_PASSWORD` | postgres | Database password |
| `DB_NAME` | bulk_email | Database name |
| `DB_SSLMODE` | disable | SSL mode (disable/require) |
| `REDIS_HOST` | redis | Redis host |
| `REDIS_PORT` | 6379 | Redis port |
| `EMAIL_MAX_WORKERS` | 50 | Concurrent email workers |
| `EMAIL_RATE_LIMIT_PER_MIN` | 1000 | Rate limit per minute |
| `JWT_SECRET` | (auto) | JWT signing secret |
| `ENCRYPTION_KEY` | (auto) | Password encryption key |

### Docker Compose Configuration

Edit `docker-compose.yml` to customize:

```yaml
services:
  api:
    environment:
      - EMAIL_MAX_WORKERS=100        # Increase workers
      - EMAIL_RATE_LIMIT_PER_MIN=2000  # Higher rate limit
```

---

## 🎯 First-Time Setup

After the platform is running, follow these steps:

### 1. Create Your First Email Provider

**Option A: Gmail SMTP (Free - 500/day)**

```bash
curl -X POST http://localhost:8080/api/v1/providers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Gmail SMTP",
    "type": "smtp",
    "config": {
      "host": "smtp.gmail.com",
      "port": 587,
      "username": "your-email@gmail.com",
      "password": "your-16-char-app-password",
      "from_email": "your-email@gmail.com",
      "from_name": "Your Name",
      "use_tls": true
    },
    "daily_limit": 500
  }'
```

**Option B: SendGrid API ($20/mo for 50k)**

```bash
curl -X POST http://localhost:8080/api/v1/providers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "SendGrid",
    "type": "sendgrid",
    "config": {
      "api_key": "SG.xxxxx",
      "from_email": "sender@yourdomain.com",
      "from_name": "Your Company"
    },
    "daily_limit": 50000
  }'
```

**Option C: Amazon SES ($0.10/1000)**

```bash
curl -X POST http://localhost:8080/api/v1/providers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Amazon SES",
    "type": "ses",
    "config": {
      "access_key_id": "AKIAXXXXXXXX",
      "secret_access_key": "xxxxxxxx",
      "region": "us-east-1",
      "from_email": "sender@yourdomain.com",
      "from_name": "Your Company"
    },
    "daily_limit": 100000
  }'
```

### 2. Test the Provider

```bash
curl -X POST http://localhost:8080/api/v1/providers/1/test
```

**Expected response:**
```json
{"message": "Provider connection successful"}
```

### 3. Create an Email List

```bash
curl -X POST http://localhost:8080/api/v1/lists \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Contacts",
    "description": "Main subscriber list"
  }'
```

### 4. Add Recipients

**Option A: Add via API**

```bash
curl -X POST http://localhost:8080/api/v1/lists/1/recipients \
  -H "Content-Type: application/json" \
  -d '{
    "recipients": [
      {"email": "john@example.com", "first_name": "John", "last_name": "Doe"},
      {"email": "jane@example.com", "first_name": "Jane", "last_name": "Smith"}
    ]
  }'
```

**Option B: Upload CSV**

Create `recipients.csv`:
```csv
email,first_name,last_name
john@example.com,John,Doe
jane@example.com,Jane,Smith
```

Upload:
```bash
curl -X POST http://localhost:8080/api/v1/lists/1/recipients \
  -F "file=@recipients.csv"
```

---

## 📧 Adding Email Providers

### Getting API Keys & Passwords

#### Gmail App Password

1. Go to https://myaccount.google.com
2. Security → 2-Step Verification → **Enable**
3. Security → App passwords → **Generate**
4. Select "Mail" and your device
5. Copy the 16-character password
6. Use this as `password` in config

#### SendGrid API Key

1. Sign up at https://sendgrid.com
2. Settings → API Keys → **Create API Key**
3. Choose "Full Access" or "Restricted Access"
4. Copy the key (starts with `SG.`)
5. Use as `api_key` in config

#### Amazon SES Credentials

1. Go to AWS Console → IAM
2. Create a new user with `AmazonSESFullAccess` policy
3. Create access key
4. Copy Access Key ID and Secret Access Key
5. Verify your sending domain in SES console

#### Mailgun API Key

1. Sign up at https://mailgun.com
2. Go to Settings → API Keys
3. Copy your Private API key
4. Get your domain from Domains section

#### Postmark Server Token

1. Sign up at https://postmarkapp.com
2. Create a Server
3. Go to Server → API Tokens
4. Copy the Server API Token

---

## 🧪 Setting Up Seed Accounts

Seed accounts are test email addresses used to verify inbox placement.

### Step 1: Create Seed Accounts

```bash
# Gmail seed
curl -X POST http://localhost:8080/api/v1/seed-accounts \
  -H "Content-Type: application/json" \
  -d '{
    "email": "your-seed@gmail.com",
    "password": "gmail-app-password",
    "provider": "gmail"
  }'

# Outlook seed
curl -X POST http://localhost:8080/api/v1/seed-accounts \
  -H "Content-Type: application/json" \
  -d '{
    "email": "your-seed@outlook.com",
    "password": "outlook-app-password",
    "provider": "outlook"
  }'

# Yahoo seed
curl -X POST http://localhost:8080/api/v1/seed-accounts \
  -H "Content-Type: application/json" \
  -d '{
    "email": "your-seed@yahoo.com",
    "password": "yahoo-app-password",
    "provider": "yahoo"
  }'
```

### Step 2: Get App Passwords

**Gmail:**
1. https://myaccount.google.com/apppasswords
2. Generate for "Mail"

**Outlook:**
1. https://account.microsoft.com/security
2. Advanced security options → App passwords

**Yahoo:**
1. https://login.yahoo.com/account/security
2. Generate app password

### Step 3: List Your Seed Accounts

```bash
curl http://localhost:8080/api/v1/seed-accounts
```

### Step 4: Run Inbox Placement Test

```bash
curl -X POST http://localhost:8080/api/v1/seed-test-advanced \
  -H "Content-Type: application/json" \
  -d '{
    "provider_id": 1,
    "subject": "Inbox Placement Test",
    "html_body": "<h1>Hello!</h1><p>Testing inbox delivery.</p>",
    "wait_minutes": 2
  }'
```

### Step 5: Check Results

```bash
curl http://localhost:8080/api/v1/seed-test-runs/1
```

---

## 📬 Running Your First Campaign

### Step 1: Create Campaign

```bash
curl -X POST http://localhost:8080/api/v1/campaigns \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Welcome Campaign",
    "subject": "Hello {{first_name}}!",
    "from_email": "your@email.com",
    "from_name": "Your Company",
    "html_body": "<h1>Welcome, {{first_name}}!</h1><p>Thanks for joining us.</p>",
    "provider_id": 1,
    "list_id": 1
  }'
```

### Step 2: Start Campaign

```bash
curl -X POST http://localhost:8080/api/v1/campaigns/1/start
```

### Step 3: Monitor Progress

```bash
# Real-time progress
curl http://localhost:8080/api/v1/campaigns/1/progress

# Delivery events
curl http://localhost:8080/api/v1/campaigns/1/events

# Statistics
curl http://localhost:8080/api/v1/campaigns/1/stats
```

### Step 4: Export Results

```bash
curl http://localhost:8080/api/v1/campaigns/1/export > campaign_events.csv
```

---

## 🔧 Troubleshooting

### Common Issues

#### 1. "Connection refused" on port 8080

```bash
# Check if containers are running
docker-compose ps

# Restart all services
docker-compose down && docker-compose up -d
```

#### 2. Database connection error

```bash
# Check PostgreSQL is healthy
docker-compose logs postgres

# Reset database
docker-compose down -v
docker-compose up -d
```

#### 3. Redis connection error

```bash
# Check Redis is running
docker exec email-redis redis-cli ping
# Expected: PONG
```

#### 4. "Provider not found"

```bash
# List all providers
curl http://localhost:8080/api/v1/providers

# Create provider if empty
# (see Adding Email Providers section)
```

#### 5. Build fails with Go errors

```bash
# Clean and rebuild
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

#### 6. Seed account IMAP connection fails

- Verify app password (not regular password)
- Check 2FA is enabled
- Ensure IMAP is enabled in email settings
- Check firewall allows port 993

### Viewing Logs

```bash
# All logs
docker-compose logs -f

# API logs only
docker-compose logs -f api

# Database logs
docker-compose logs -f postgres
```

### Health Checks

```bash
# API health
curl http://localhost:8080/health

# Database connection
docker exec email-postgres pg_isready -U postgres

# Redis connection
docker exec email-redis redis-cli ping
```

---

## 🚀 Production Deployment

### Security Checklist

- [ ] Change `JWT_SECRET` to a strong random value
- [ ] Change `ENCRYPTION_KEY` to 32-character random value
- [ ] Change database password
- [ ] Enable SSL for database (`DB_SSLMODE=require`)
- [ ] Use HTTPS (add reverse proxy like Nginx)
- [ ] Restrict CORS origins
- [ ] Set up proper DNS records (SPF, DKIM, DMARC)

### Environment Variables for Production

```bash
# .env.production
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

DB_HOST=your-db-host.com
DB_PORT=5432
DB_USER=bulk_email_user
DB_PASSWORD=super-secure-password-here
DB_NAME=bulk_email
DB_SSLMODE=require

REDIS_HOST=your-redis-host.com
REDIS_PORT=6379
REDIS_PASSWORD=redis-password

JWT_SECRET=generate-64-char-random-string
ENCRYPTION_KEY=generate-32-char-random-string

EMAIL_MAX_WORKERS=100
EMAIL_RATE_LIMIT_PER_MIN=5000
```

### Using Docker in Production

```bash
# Build production image
docker build -t bulk-email-platform:prod .

# Run with production env
docker run -d \
  --name email-api \
  --env-file .env.production \
  -p 8080:8080 \
  bulk-email-platform:prod
```

### Nginx Reverse Proxy (HTTPS)

```nginx
server {
    listen 443 ssl;
    server_name email.yourdomain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

---

## 📊 API Reference Quick Start

### Essential Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check |
| `/api/v1/providers` | GET, POST | Manage providers |
| `/api/v1/lists` | GET, POST | Manage email lists |
| `/api/v1/campaigns` | GET, POST | Manage campaigns |
| `/api/v1/campaigns/:id/start` | POST | Start campaign |
| `/api/v1/campaigns/:id/progress` | GET | Get progress |
| `/api/v1/seed-accounts` | GET, POST | Manage seeds |
| `/api/v1/seed-test-advanced` | POST | Run inbox test |
| `/api/v1/suppressions` | GET, POST | Manage suppressions |

### Full API Documentation

See the API section in [README.md](./README.md#api-reference)

---

## 📚 Additional Resources

| Document | Description |
|----------|-------------|
| [README.md](./README.md) | Platform overview |
| [DNS_SETUP_GUIDE.md](./DNS_SETUP_GUIDE.md) | DNS for 95% inbox |
| [PROVIDER_COMPARISON.md](./PROVIDER_COMPARISON.md) | Compare providers |
| [INBOX_VERIFICATION_GUIDE.md](./INBOX_VERIFICATION_GUIDE.md) | IMAP verification |
| [SOLUTION_COMPARISON.md](./SOLUTION_COMPARISON.md) | Go vs Python |

---

## 🆘 Getting Help

### Check Logs

```bash
docker-compose logs -f api
```

### Reset Everything

```bash
docker-compose down -v
docker-compose up -d --build
```

### Verify Setup

```bash
# 1. Health check
curl http://localhost:8080/health

# 2. List providers
curl http://localhost:8080/api/v1/providers

# 3. Test provider
curl -X POST http://localhost:8080/api/v1/providers/1/test

# 4. View dashboard
# Open http://localhost:8080 in browser
```

---

**🎉 Setup Complete!**

You're now ready to:
1. ✅ Send bulk emails (up to 10k+ per campaign)
2. ✅ Track delivery events
3. ✅ Verify inbox placement
4. ✅ Export reports

**Start by adding your email provider and running a test campaign!**
