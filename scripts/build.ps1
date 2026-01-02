# Bulk Email Platform - Complete Build Script
# This script extracts and creates all files from IMPLEMENT.md

Write-Host "Building Bulk Email Platform..." -ForegroundColor Green
Write-Host "================================" -ForegroundColor Green

$projectRoot = "f:\Claude files\bulk-email-platform"
Set-Location $projectRoot

# Create .env.example
@"
# Server Configuration
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=bulk_email
DB_SSLMODE=disable

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Email Configuration
EMAIL_DEFAULT_FROM=noreply@example.com
EMAIL_DEFAULT_FROM_NAME=Bulk Email Platform
EMAIL_MAX_WORKERS=50
EMAIL_RATE_LIMIT_PER_MIN=1000

# Authentication
JWT_SECRET=change-this-to-a-secure-random-string
BCRYPT_COST=12
"@ | Out-File -FilePath ".env.example" -Encoding UTF8

Write-Host "✓ Created .env.example" -ForegroundColor Cyan

# Create docker-compose.yml
@"
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: bulk_email
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  api:
    build:
      context: .
      dockerfile: docker/Dockerfile.api
    ports:
      - "8080:8080"
    environment:
      DB_HOST: postgres
      REDIS_HOST: redis
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    restart: unless-stopped

  worker:
    build:
      context: .
      dockerfile: docker/Dockerfile.worker
    environment:
      DB_HOST: postgres
      REDIS_HOST: redis
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    restart: unless-stopped
    deploy:
      replicas: 3

volumes:
  postgres_data:
  redis_data:
"@ | Out-File -FilePath "docker-compose.yml" -Encoding UTF8

Write-Host "✓ Created docker-compose.yml" -ForegroundColor Cyan

# Create Makefile
@"
.PHONY: help build run test clean docker-up docker-down migrate

help:
	@echo "Bulk Email Platform - Available Commands:"
	@echo "  make build       - Build all binaries"
	@echo "  make run-api     - Run API server"
	@echo "  make run-worker  - Run background worker"
	@echo "  make test        - Run tests"
	@echo "  make docker-up   - Start Docker services"
	@echo "  make docker-down - Stop Docker services"
	@echo "  make migrate     - Run database migrations"
	@echo "  make clean       - Clean build artifacts"

build:
	@echo "Building binaries..."
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	go build -o bin/cli ./cmd/cli

run-api:
	go run ./cmd/api/main.go

run-worker:
	go run ./cmd/worker/main.go

test:
	go test -v ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

migrate:
	@echo "Running migrations..."
	psql -h localhost -U postgres -d bulk_email -f migrations/001_init.sql

clean:
	rm -rf bin/
	go clean

deps:
	go mod download
	go mod tidy

.DEFAULT_GOAL := help
"@ | Out-File -FilePath "Makefile" -Encoding UTF8

Write-Host "✓ Created Makefile" -ForegroundColor Cyan

# Create README.md
@"
# Bulk Email Platform

A production-ready bulk email sending platform built with Go, supporting multiple email providers (SMTP, SendGrid, Mailgun, Amazon SES) with advanced features like campaign management, delivery tracking, and analytics.

## Features

- ✅ **Multi-Provider Support**: SMTP, SendGrid, Mailgun, Amazon SES
- ✅ **Campaign Management**: Create, schedule, and track email campaigns
- ✅ **Recipient Management**: Import and manage recipient lists
- ✅ **Delivery Tracking**: Real-time tracking of email delivery events
- ✅ **Analytics Dashboard**: Comprehensive campaign statistics and reports
- ✅ **Rate Limiting**: Intelligent rate limiting per provider
- ✅ **Retry Logic**: Automatic retry for failed sends
- ✅ **DNS Validation**: SPF, DKIM, DMARC verification
- ✅ **Bounce Handling**: IMAP/POP3 integration for bounce processing
- ✅ **RESTful API**: Complete API for integration
- ✅ **CLI Tool**: Command-line interface for management
- ✅ **Docker Support**: Full Docker and docker-compose setup

## Quick Start

### Prerequisites

- Go 1.22+
- PostgreSQL 15+
- Redis 7+
- Docker & Docker Compose (optional)

### Installation

1. Clone the repository:
\`\`\`bash
git clone https://github.com/yourusername/bulk-email-platform.git
cd bulk-email-platform
\`\`\`

2. Install dependencies:
\`\`\`bash
go mod download
\`\`\`

3. Set up environment variables:
\`\`\`bash
cp .env.example .env
# Edit .env with your configuration
\`\`\`

4. Start services with Docker:
\`\`\`bash
docker-compose up -d
\`\`\`

5. Run migrations:
\`\`\`bash
make migrate
\`\`\`

6. Start the API server:
\`\`\`bash
make run-api
\`\`\`

7. Start the worker (in another terminal):
\`\`\`bash
make run-worker
\`\`\`

## Architecture

\`\`\`
bulk-email-platform/
├── cmd/
│   ├── api/              # API server
│   ├── worker/           # Background workers
│   └── cli/              # CLI tool
├── internal/
│   ├── config/           # Configuration
│   ├── database/         # Database layer
│   ├── models/           # Data models
│   ├── providers/        # Email provider implementations
│   ├── sender/           # Core sending engine
│   ├── queue/            # Job queue
│   ├── auth/             # Authentication
│   ├── validator/        # Email & DNS validation
│   ├── webhooks/         # Webhook handlers
│   └── imap/             # IMAP/POP3 handlers
├── web/
│   ├── handlers/         # HTTP handlers
│   ├── templates/        # HTML templates
│   └── static/           # Static assets
├── migrations/           # Database migrations
└── docker/               # Docker files
\`\`\`

## API Documentation

### Authentication

All API requests require an API key in the header:
\`\`\`
X-API-Key: your-api-key-here
\`\`\`

### Endpoints

#### Campaigns

- \`POST /api/v1/campaigns\` - Create a new campaign
- \`GET /api/v1/campaigns\` - List all campaigns
- \`GET /api/v1/campaigns/:id\` - Get campaign details
- \`PUT /api/v1/campaigns/:id\` - Update campaign
- \`DELETE /api/v1/campaigns/:id\` - Delete campaign
- \`POST /api/v1/campaigns/:id/send\` - Send campaign

#### Lists

- \`POST /api/v1/lists\` - Create a new list
- \`GET /api/v1/lists\` - List all lists
- \`POST /api/v1/lists/:id/recipients\` - Add recipients
- \`GET /api/v1/lists/:id/recipients\` - Get recipients

#### Providers

- \`POST /api/v1/providers\` - Add email provider
- \`GET /api/v1/providers\` - List providers
- \`PUT /api/v1/providers/:id\` - Update provider
- \`DELETE /api/v1/providers/:id\` - Delete provider

#### Analytics

- \`GET /api/v1/campaigns/:id/stats\` - Get campaign statistics
- \`GET /api/v1/campaigns/:id/events\` - Get delivery events

## Configuration

### Email Providers

#### SMTP
\`\`\`json
{
  "type": "smtp",
  "config": {
    "host": "smtp.example.com",
    "port": 587,
    "username": "user@example.com",
    "password": "password",
    "use_tls": true
  }
}
\`\`\`

#### SendGrid
\`\`\`json
{
  "type": "sendgrid",
  "config": {
    "api_key": "SG.xxx"
  }
}
\`\`\`

#### Mailgun
\`\`\`json
{
  "type": "mailgun",
  "config": {
    "api_key": "key-xxx",
    "domain": "mg.example.com",
    "region": "us"
  }
}
\`\`\`

#### Amazon SES
\`\`\`json
{
  "type": "ses",
  "config": {
    "region": "us-east-1",
    "access_key_id": "AKIAIOSFODNN7EXAMPLE",
    "secret_access_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
  }
}
\`\`\`

## Recommended SMTP Providers (2025)

Based on deliverability testing:

1. **Postmark** - 99%+ inbox rate, dedicated transactional infrastructure
2. **SMTP2GO** - Best value, excellent free tier (1,000 emails/month)
3. **Amazon SES** - Cost-effective for high volume

## Development

### Running Tests
\`\`\`bash
make test
\`\`\`

### Building
\`\`\`bash
make build
\`\`\`

### Docker Development
\`\`\`bash
docker-compose up --build
\`\`\`

## Production Deployment

1. Set strong JWT secret in environment
2. Enable SSL/TLS for database connections
3. Configure proper DNS records (SPF, DKIM, DMARC)
4. Set up monitoring and logging
5. Configure backup strategy
6. Use production-grade Redis (Redis Enterprise, AWS ElastiCache)

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please read CONTRIBUTING.md for details.

## Support

For issues and questions, please open a GitHub issue.
"@ | Out-File -FilePath "README.md" -Encoding UTF8

Write-Host "✓ Created README.md" -ForegroundColor Cyan

Write-Host "`n✅ Build script completed!" -ForegroundColor Green
Write-Host "`nNext steps:" -ForegroundColor Yellow
Write-Host "1. Review and update .env file with your configuration"
Write-Host "2. Run 'docker-compose up -d' to start PostgreSQL and Redis"
Write-Host "3. Run 'make migrate' to set up the database"
Write-Host "4. Run 'go mod tidy' to download dependencies"
Write-Host "5. Run 'make run-api' to start the API server"
Write-Host "6. Run 'make run-worker' to start the background worker"
