# Notification Service

A scalable, production-oriented notification platform built with **Go, Gin, PostgreSQL, GORM, Redis, and RabbitMQ**. It provides a centralized infrastructure for delivering Email, SMS, Push, and In-App notifications through asynchronous processing, reliable message delivery, and pluggable notification providers.

The system follows a **Modular Monolith Architecture** with independently executable API and Worker processes, making it easier to develop, maintain, test, and scale.

---

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Project Structure](#project-structure)
- [Notification Lifecycle](#notification-lifecycle)
- [Database Design](#database-design)
- [API Documentation](#api-documentation)
- [Getting Started](#getting-started)
- [Environment Configuration](#environment-configuration)
- [Running the Application](#running-the-application)
- [Background Workers](#background-workers)
- [Reliability and Fault Tolerance](#reliability-and-fault-tolerance)
- [Security](#security)
- [Testing](#testing)
- [Monitoring and Observability](#monitoring-and-observability)
- [Deployment](#deployment)
- [Development Roadmap](#development-roadmap)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

The Notification Service centralizes notification delivery for multiple applications and organizations.

Instead of integrating email, SMS, and push notification providers separately into every application, clients communicate with a single notification API.

The platform handles:

- Notification creation and validation.
- Template rendering and personalization.
- Asynchronous message processing.
- Provider selection and fallback.
- Retry management and failure recovery.
- Scheduled and bulk notifications.
- Delivery status tracking.
- User notification preferences.
- Webhook processing and event tracking.

The architecture is designed around reliability, extensibility, and horizontal scalability.

## Key Features

### Notification Channels

| Channel | Capabilities                             | Providers                |
| ------- | ---------------------------------------- | ------------------------ |
| Email   | Transactional, bulk, HTML templates      | Resend, SMTP, Amazon SES |
| SMS     | OTP, transactional SMS                   | Twilio, Vonage           |
| Push    | Device and topic notifications           | Firebase FCM, APNs       |
| In-App  | Persistent notifications and read status | Internal                 |

### Core Functionality

- Centralized notification management.
- Multi-tenant application support.
- JWT authentication and API key management.
- Role-based access control (RBAC).
- Dynamic notification templates.
- Multi-language template support.
- User-specific notification preferences.
- Scheduled and recurring notifications.
- Bulk notification processing.
- Notification history and delivery tracking.
- Device registration and management.

### Advanced Engineering Features

| Feature                 | Implementation             |
| ----------------------- | -------------------------- |
| Asynchronous Processing | RabbitMQ                   |
| Background Workers      | Independent Go processes   |
| Caching                 | Redis                      |
| Retry Mechanism         | Exponential backoff        |
| Dead Letter Queue       | RabbitMQ DLQ               |
| Idempotency             | Idempotency keys           |
| Rate Limiting           | Redis-based                |
| Circuit Breaker         | Provider-level protection  |
| Provider Fallback       | Multiple provider adapters |
| Transactional Outbox    | PostgreSQL                 |
| Distributed Locking     | Redis                      |
| Webhook Verification    | HMAC signatures            |
| Database Transactions   | GORM                       |
| Structured Logging      | Zap                        |
| Metrics                 | Prometheus                 |
| API Documentation       | Swagger / OpenAPI          |

---

## Technology Stack

| Category           | Technology           |
| ------------------ | -------------------- |
| Language           | Go                   |
| Framework          | Gin                  |
| ORM                | GORM                 |
| Database           | PostgreSQL           |
| Cache              | Redis                |
| Message Broker     | RabbitMQ             |
| Authentication     | JWT                  |
| Authorization      | RBAC                 |
| Email              | Resend / SMTP        |
| SMS                | Twilio               |
| Push Notifications | Firebase Admin SDK   |
| Logging            | Zap                  |
| Monitoring         | Prometheus + Grafana |
| API Documentation  | Swagger              |
| Containerization   | Docker               |
| Orchestration      | Docker Compose       |
| CI/CD              | GitHub Actions       |
| Testing            | Go Testing           |
| Load Testing       | k6                   |

---

## System Architecture

```text
                 Client Applications
                         |
                         v
                    API Gateway
                         |
                         v
                  Notification API
                         |
          +--------------+--------------+
          |              |              |
          v              v              v
      Validation     Authentication   Rate Limiting
          |              |              |
          +--------------+--------------+
                         |
                         v
                Notification Service
                         |
             +-----------+-----------+
             |                       |
             v                       v
         PostgreSQL              Redis Cache
             |
             v
       Transactional Outbox
             |
             v
       Outbox Dispatcher
             |
             v
          RabbitMQ
             |
       +-----+-----+
       |     |     |
       v     v     v
     Email  SMS   Push
     Queue Queue  Queue
       |     |     |
       v     v     v
     Email  SMS   Push
     Worker Worker Worker
       |     |     |
       v     v     v
     Email  SMS   FCM / APNs
    Provider Provider Provider
       |     |     |
       +-----+-----+
             |
             v
       Delivery Tracking
             |
             v
         PostgreSQL
             |
             v
      Webhook Processing
```

### Architectural Principles

- Separation of concerns.
- Dependency injection.
- Repository and service patterns.
- Provider abstraction.
- Event-driven processing.
- Asynchronous communication.
- Fault isolation.
- Stateless API instances.
- Independently scalable workers.

---

## Project Structure

```text
notification-service/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── scheduler/
│       └── main.go
│
├── internal/
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── database/
│   │   ├── postgres.go
│   │   ├── redis.go
│   │   └── migrations.go
│   │
│   ├── domain/
│   │   ├── user.go
│   │   ├── organization.go
│   │   ├── notification.go
│   │   ├── template.go
│   │   ├── device.go
│   │   ├── preference.go
│   │   ├── job.go
│   │   ├── attempt.go
│   │   └── outbox.go
│   │
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── notification_handler.go
│   │   ├── email_handler.go
│   │   ├── sms_handler.go
│   │   ├── push_handler.go
│   │   ├── template_handler.go
│   │   ├── preference_handler.go
│   │   └── webhook_handler.go
│   │
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── api_key.go
│   │   ├── rate_limit.go
│   │   ├── tenant.go
│   │   ├── cors.go
│   │   └── recovery.go
│   │
│   ├── repositories/
│   │   ├── user_repository.go
│   │   ├── notification_repository.go
│   │   ├── template_repository.go
│   │   ├── device_repository.go
│   │   ├── preference_repository.go
│   │   ├── attempt_repository.go
│   │   └── outbox_repository.go
│   │
│   ├── services/
│   │   ├── auth_service.go
│   │   ├── notification_service.go
│   │   ├── email_service.go
│   │   ├── sms_service.go
│   │   ├── push_service.go
│   │   ├── template_service.go
│   │   ├── scheduler_service.go
│   │   └── preference_service.go
│   │
│   ├── providers/
│   │   ├── email/
│   │   │   ├── provider.go
│   │   │   ├── mock.go
│   │   │   ├── resend.go
│   │   │   └── smtp.go
│   │   ├── sms/
│   │   │   ├── provider.go
│   │   │   ├── mock.go
│   │   │   └── twilio.go
│   │   └── push/
│   │       ├── provider.go
│   │       ├── mock.go
│   │       └── firebase.go
│   │
│   ├── queue/
│   │   ├── rabbitmq.go
│   │   ├── publisher.go
│   │   ├── consumer.go
│   │   └── topology.go
│   │
│   ├── workers/
│   │   ├── email_worker.go
│   │   ├── sms_worker.go
│   │   ├── push_worker.go
│   │   └── outbox_worker.go
│   │
│   ├── scheduler/
│   │   ├── scheduler.go
│   │   └── scheduled_jobs.go
│   │
│   ├── resilience/
│   │   ├── retry.go
│   │   ├── circuit_breaker.go
│   │   ├── fallback.go
│   │   └── idempotency.go
│   │
│   ├── templates/
│   │   ├── renderer.go
│   │   └── validator.go
│   │
│   ├── observability/
│   │   ├── logger.go
│   │   ├── metrics.go
│   │   └── tracing.go
│   │
│   ├── security/
│   │   ├── jwt.go
│   │   ├── hashing.go
│   │   └── webhook.go
│   │
│   └── router/
│       └── router.go
│
├── migrations/
│   ├── 000001_create_users.up.sql
│   ├── 000002_create_organizations.up.sql
│   ├── 000003_create_notifications.up.sql
│   ├── 000004_create_templates.up.sql
│   ├── 000005_create_devices.up.sql
│   └── 000006_create_outbox.up.sql
│
├── docs/
│   ├── architecture.md
│   ├── database-schema.md
│   ├── api-reference.md
│   └── deployment.md
│
├── tests/
│   ├── unit/
│   ├── integration/
│   ├── e2e/
│   └── mocks/
│
├── deployments/
│   ├── docker/
│   │   └── Dockerfile
│   └── prometheus/
│       └── prometheus.yml
│
├── scripts/
│   ├── migrate.sh
│   ├── seed.sh
│   └── dev.sh
│
├── .github/
│   └── workflows/
│       ├── ci.yml
│       └── docker.yml
│
├── .env.example
├── .gitignore
├── .dockerignore
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## Notification Lifecycle

Every notification follows a controlled lifecycle.

```text
       CREATED
          |
          v
        QUEUED
          |
          v
      PROCESSING
          |
     +----+----+
     |         |
     v         v
    SENT      FAILED
     |         |
     v         v
 DELIVERED   RETRYING
     |         |
     v         v
    READ    DEAD LETTER
```

### Notification Statuses

| Status     | Description                      |
| ---------- | -------------------------------- |
| pending    | Notification created             |
| queued     | Waiting for worker processing    |
| processing | Worker is processing the request |
| sent       | Provider accepted the message    |
| delivered  | Delivery confirmed by provider   |
| failed     | Delivery permanently failed      |
| retrying   | Waiting for another attempt      |
| cancelled  | Notification cancelled           |
| read       | Recipient read the notification  |

**Important:** `sent` and `delivered` are different states. Provider acceptance does not guarantee final delivery.

---

## Database Design

Core entities include:

| Entity                   | Purpose                     |
| ------------------------ | --------------------------- |
| users                    | User accounts               |
| organizations            | Tenant information          |
| api_keys                 | Application API credentials |
| notifications            | Notification records        |
| notification_templates   | Reusable templates          |
| template_versions        | Template version history    |
| notification_preferences | Channel preferences         |
| devices                  | Push device tokens          |
| notification_jobs        | Processing jobs             |
| notification_attempts    | Delivery attempts           |
| notification_events      | Lifecycle events            |
| outbox_events            | Transactional outbox        |
| provider_configs         | Provider configuration      |
| scheduled_notifications  | Scheduled jobs              |
| webhook_events           | Provider webhook records    |
| suppression_list         | Blocked recipients          |

### Database Considerations

- UUID primary keys.
- Foreign key constraints.
- Composite indexes for tenant-scoped queries.
- Unique idempotency constraints.
- Indexed notification status and creation time.
- Database transactions.
- Migration-based schema management.
- Retention and archival policies.

See [docs/database-schema.md](docs/database-schema.md) for detailed entity relationships.

---

## API Documentation

Base URL:

```text
http://localhost:8080/api/v1
```

### Authentication

| Method | Endpoint         | Description       |
| ------ | ---------------- | ----------------- |
| POST   | `/auth/register` | Register account  |
| POST   | `/auth/login`    | Authenticate user |
| POST   | `/api-keys`      | Generate API key  |
| GET    | `/api-keys`      | List API keys     |
| DELETE | `/api-keys/:id`  | Revoke API key    |

### Notifications

| Method | Endpoint                    | Description                   |
| ------ | --------------------------- | ----------------------------- |
| POST   | `/notifications`            | Create notification           |
| POST   | `/notifications/bulk`       | Create bulk notifications     |
| GET    | `/notifications`            | List notifications            |
| GET    | `/notifications/:id`        | Get notification details      |
| POST   | `/notifications/:id/retry`  | Retry failed notification     |
| POST   | `/notifications/:id/cancel` | Cancel scheduled notification |

### Email

| Method | Endpoint            | Description      |
| ------ | ------------------- | ---------------- |
| POST   | `/email/send`       | Send email       |
| POST   | `/email/bulk`       | Send bulk email  |
| GET    | `/email/:id/status` | Get email status |

### SMS

| Method | Endpoint          | Description    |
| ------ | ----------------- | -------------- |
| POST   | `/sms/send`       | Send SMS       |
| GET    | `/sms/:id/status` | Get SMS status |

### Push Notifications

| Method | Endpoint                | Description            |
| ------ | ----------------------- | ---------------------- |
| POST   | `/push/send`            | Send push notification |
| POST   | `/push/register-device` | Register device        |
| DELETE | `/push/devices/:id`     | Remove device          |

### Templates

| Method | Endpoint                 | Description      |
| ------ | ------------------------ | ---------------- |
| POST   | `/templates`             | Create template  |
| GET    | `/templates`             | List templates   |
| GET    | `/templates/:id`         | Get template     |
| PUT    | `/templates/:id`         | Update template  |
| DELETE | `/templates/:id`         | Delete template  |
| POST   | `/templates/:id/preview` | Preview template |

### Preferences

| Method | Endpoint       | Description        |
| ------ | -------------- | ------------------ |
| GET    | `/preferences` | Get preferences    |
| PUT    | `/preferences` | Update preferences |

### Webhooks

| Method | Endpoint          | Description           |
| ------ | ----------------- | --------------------- |
| POST   | `/webhooks/email` | Email provider events |
| POST   | `/webhooks/sms`   | SMS provider events   |
| POST   | `/webhooks/push`  | Push provider events  |

---

## Getting Started

### Prerequisites

Install the following:

- Go 1.23+
- Docker
- Docker Compose
- Git

External provider credentials are optional when using mock providers.

### 1. Clone Repository

```bash
git clone https://github.com/alive1258/notification-service.git

cd notification-service
```

### 2. Configure Environment Variables

```bash
cp .env.example .env
```

Update the configuration according to your local environment.

### 3. Start Infrastructure

```bash
docker compose up -d postgres redis rabbitmq
```

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run Database Migrations

```bash
make migrate-up
```

### 6. Start API Server

```bash
go run cmd/api/main.go
```

### 7. Start Background Worker

Open another terminal:

```bash
go run cmd/worker/main.go
```

### 8. Start Scheduler

```bash
go run cmd/scheduler/main.go
```

The API will be available at:

```text
http://localhost:8080
```

---

## Environment Configuration

Create a `.env` file using the following template:

```env
# Application
APP_ENV=development
APP_PORT=8080
APP_NAME=notification-service

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=notification_db
DB_SSLMODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# RabbitMQ
RABBITMQ_URL=amqp://guest:guest@localhost:5672/

# Authentication
JWT_SECRET=replace_with_secure_secret
JWT_EXPIRATION=24h

# Providers
EMAIL_PROVIDER=mock
SMS_PROVIDER=mock
PUSH_PROVIDER=mock

# Email
RESEND_API_KEY=

# SMS
TWILIO_ACCOUNT_SID=
TWILIO_AUTH_TOKEN=
TWILIO_PHONE_NUMBER=

# Firebase
FIREBASE_CREDENTIALS_FILE=

# Notification Processing
MAX_RETRY_ATTEMPTS=5
RETRY_INITIAL_DELAY=5s
RETRY_MAX_DELAY=5m

# Observability
LOG_LEVEL=debug
METRICS_ENABLED=true
METRICS_PORT=9090
```

Never commit real credentials or production secrets.

---

## Background Workers

Workers consume messages from RabbitMQ and process notifications independently of the API server.

### Worker Responsibilities

**Email Worker**

- Load notification data.
- Render email templates.
- Select email provider.
- Send email.
- Record delivery attempts.
- Update notification status.

**SMS Worker**

- Validate recipient phone number.
- Process SMS templates.
- Send through SMS provider.
- Track delivery status.
- Handle provider errors.

**Push Worker**

- Retrieve registered devices.
- Validate device tokens.
- Send push notifications.
- Handle invalid tokens.
- Record delivery information.

**Outbox Worker**

- Retrieve unpublished outbox events.
- Publish events to RabbitMQ.
- Mark successfully published events.
- Retry failed publishing operations.

---

## Reliability and Fault Tolerance

### Retry Mechanism

Failed jobs are retried using exponential backoff.

```text
Attempt 1 → 5 seconds
Attempt 2 → 10 seconds
Attempt 3 → 20 seconds
Attempt 4 → 40 seconds
Attempt 5 → Dead Letter Queue
```

Actual delays are configurable and should include jitter to prevent synchronized retry spikes.

### Dead Letter Queue

Messages exceeding their retry limits are moved to a dead-letter queue for investigation and controlled reprocessing.

### Idempotency

Clients can provide an idempotency key to prevent duplicate notification creation when requests are repeated.

### Circuit Breaker

Provider-specific circuit breakers prevent repeated calls to unhealthy external services.

### Provider Fallback

If the primary provider becomes unavailable, the system can attempt delivery through a configured secondary provider.

### Transactional Outbox

Notification records and corresponding outbox events are committed within the same database transaction.

A separate dispatcher publishes committed events to RabbitMQ, avoiding the database-and-message-broker dual-write problem.

### Rate Limiting

Redis-based rate limiting protects:

- API endpoints.
- Individual tenants.
- Notification channels.
- External provider quotas.

### Delivery Guarantees

RabbitMQ processing should be designed around at-least-once delivery. Consumers must be idempotent because duplicate message delivery is possible.

---

## Security

- JWT authentication.
- Hashed API keys.
- Role-based authorization.
- Tenant-level access isolation.
- Input validation.
- Request size limits.
- Rate limiting.
- HMAC webhook signature verification.
- Secret management.
- Encrypted provider credentials.
- Secure device token handling.
- Audit logging.
- HTTPS in production.

---

## Testing

Run all unit tests:

```bash
go test ./...
```

Run tests with race detection:

```bash
go test -race ./...
```

Run tests with coverage:

```bash
go test -coverprofile=coverage.out ./...

go tool cover -html=coverage.out
```

### Testing Strategy

| Test Type   | Scope                                               |
| ----------- | --------------------------------------------------- |
| Unit        | Services, validation, utilities                     |
| Integration | PostgreSQL, Redis, RabbitMQ                         |
| Provider    | Mock and external provider adapters                 |
| API         | HTTP endpoints and middleware                       |
| E2E         | Complete notification lifecycle                     |
| Load        | High-volume processing                              |
| Failure     | Provider outages and retries                        |
| Security    | Authentication, authorization, webhook verification |

---

## Monitoring and Observability

The system exposes operational metrics for Prometheus.

Recommended metrics:

- `notifications_created_total`
- `notifications_sent_total`
- `notifications_failed_total`
- `notification_delivery_duration_seconds`
- `notification_queue_depth`
- `notification_retry_total`
- `provider_request_duration_seconds`
- `provider_error_total`
- `worker_processing_total`

Monitor:

- API latency.
- Queue depth.
- Worker throughput.
- Delivery success rate.
- Provider availability.
- Retry frequency.
- Dead-letter queue size.
- Database connection usage.
- Redis health.

Grafana dashboards can visualize these metrics and help identify delivery bottlenecks.

---

## Deployment

### Docker Compose

Start all infrastructure and application services:

```bash
docker compose up -d --build
```

View running containers:

```bash
docker compose ps
```

View application logs:

```bash
docker compose logs -f api worker
```

Stop services:

```bash
docker compose down
```

### Production Deployment Considerations

- Use managed PostgreSQL where possible.
- Use managed Redis and RabbitMQ.
- Store secrets in a dedicated secrets manager.
- Run multiple API instances behind a load balancer.
- Scale workers independently.
- Configure database backups.
- Enable TLS.
- Configure monitoring and alerts.
- Implement graceful shutdown.
- Establish queue recovery procedures.

---

## Development Roadmap

- [x] Project architecture design
- [x] Core technology selection
- [ ] Project initialization
- [ ] PostgreSQL integration
- [ ] Redis integration
- [ ] RabbitMQ integration
- [ ] Authentication and API keys
- [ ] Notification management
- [ ] Email integration
- [ ] SMS integration
- [ ] Push notification integration
- [ ] Template management
- [ ] Background workers
- [ ] Transactional outbox
- [ ] Retry and dead-letter handling
- [ ] Idempotency
- [ ] Circuit breaker and provider fallback
- [ ] Notification scheduling
- [ ] Multi-tenancy
- [ ] Webhook processing
- [ ] Automated testing
- [ ] Prometheus and Grafana
- [ ] Docker deployment
- [ ] CI/CD pipeline
- [ ] Production deployment

---

## Contributing

Contributions, suggestions, bug reports, and feature requests are welcome.

1. Fork the repository.
2. Create a feature branch.
3. Implement your changes.
4. Add appropriate tests.
5. Submit a pull request.

Please follow Go coding conventions and maintain the existing architectural boundaries.

---

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

---

## Author

**Md. Zamirul Kabir Sajib**

Software Engineer | Backend & Full-Stack Development

- GitHub: [@alive1258](https://github.com/alive1258)
- LinkedIn: [Zamirul Kabir](https://www.linkedin.com/in/zamirul-kabir-575a41279/)
- Portfolio: [Personal Portfolio](https://alive1258.github.io/portfolio-zamirul-kabir)

---

**Built with Go. Designed for reliability. Engineered for scale.**
