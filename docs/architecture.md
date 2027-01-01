# Notification Service Architecture

## Overview

A multi-tenant, event-driven notification platform supporting Email, SMS, Push and In-app channels.

## Components

### API (`cmd/api`)

- Gin HTTP server exposing `/api/v1/*`.
- JWT auth for users, API key auth for external applications.
- Creates notifications, writes to DB + transactional outbox in a single transaction.
- Runs the outbox relay (polls `outbox_events`, publishes to RabbitMQ).

### Worker (`cmd/worker`)

- Consumes per-channel queues (email/sms/push) and the `created` queue.
- Resolves templates, applies provider fallback + circuit breaker.
- Handles retries with exponential backoff, sends permanently failed jobs to DLQ.
- Runs the scheduler loop with a distributed lock (only one instance processes due jobs).

### Data Stores

- **PostgreSQL**: source of truth (notifications, templates, preferences, attempts, events, outbox).
- **Redis**: idempotency keys, rate limiting, distributed locks.
- **RabbitMQ**: async delivery, retries, DLQ.

## Flow

1. Client POSTs `/api/v1/notifications` with an optional `Idempotency-Key`.
2. API validates, resolves template, renders variables.
3. In one DB transaction: insert notification (status `pending`) + insert outbox event.
4. Outbox relay publishes `notification.created` to RabbitMQ.
5. Worker consumes `created`, marks `queued`, publishes to channel queue.
6. Channel worker calls provider chain (primary → fallback), records attempt.
7. On success: status `sent`, provider_msg_id stored; webhooks later move to `delivered`/`read`.
8. On failure: retry with exponential backoff up to `max_attempts`; after that → DLQ + status `failed`.

## Advanced Concepts Implemented

- Transactional outbox (consistency between DB and queue).
- Idempotency (Redis fast path + DB partial unique index).
- Retry with exponential backoff.
- Dead Letter Queue.
- Circuit breaker per provider.
- Provider fallback chain.
- Distributed locking for scheduler.
- Rate limiting per API key/IP.
- Webhook signature verification (HMAC-SHA256).
- Tenant isolation via `organization_id` on every query.
- Prometheus metrics for created/sent/failed/retry/DLQ/latency.
