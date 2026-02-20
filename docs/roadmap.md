# Backend Skill Roadmap for go-jwt-auth-api

This document outlines concrete enhancements you can add to this project to deepen your Go backend and system design skills. The idea is to extend the existing API in directions that reflect real-world production concerns.

---

## 1. Rate limiting & throttling (with Redis)

Goal: protect your API from abuse and demonstrate control over traffic.

- Per-IP / per-user rate limiter middleware
  - Implement a Gin middleware that:
    - Identifies the client (IP + userID from JWT if present).
    - Uses Redis to track requests in a sliding window or token bucket.
    - Returns 429 Too Many Requests when the limit is hit.
  - Patterns:
    - Fixed window (simplest).
    - Sliding window or leaky bucket (smoother).
- Endpoint-based throttling
  - Stricter limits on sensitive routes:
    - /auth/login to mitigate brute force.
    - Admin routes (/admin/users, /admin/products).
- Config-driven limits
  - Define limits in configuration (env) so they vary per environment.

---

## 2. Caching with Redis

Goal: show you understand performance and data freshness trade-offs.

- Read-through cache for products
  - Cache product details in Redis keyed by product ID.
  - Flow:
    - GET /products/:id: check Redis → fallback to MongoDB → populate Redis.
    - On update/delete: invalidate or update the cache.
- Caching expensive queries
  - E.g. featured products or stats endpoints.
  - Cache JSON responses for N seconds.
- Cache invalidation strategy
  - Per-item invalidation on write.
  - TTL-based expiration for eventually consistent data.

---

## 3. Observability: logging, metrics, tracing

Goal: demonstrate you can operate and debug services in production.

- Structured logging
  - Replace log.Printf with a structured logger (zap, zerolog, etc.).
  - Include:
    - Request ID (correlation ID).
    - User ID (if authenticated).
    - Route, method, latency, status code.
- Request logging middleware
  - Gin middleware that logs for every request.
- Metrics
  - Expose Prometheus metrics:
    - HTTP request count by path/method/status.
    - Request duration histograms.
    - DB operation latency.
- Tracing (OpenTelemetry)
  - Instrument handlers and repository calls.
  - Even a basic setup with a local exporter is valuable.

---

## 4. Robust configuration & environments

Goal: show 12-factor style discipline and environment separation.

- Config struct for multiple environments
  - ENV=development|staging|production.
  - Adjust logging level, CORS, rate limits, DB URIs by environment.
- Graceful shutdown with context
  - Ensure:
    - HTTP server shuts down gracefully with timeouts.
    - Mongo client disconnects cleanly.
- Health and readiness endpoints
  - Keep /health and add /readyz that checks Mongo/Redis connectivity.

---

## 5. Security hardening

Goal: go deeper than “we use JWT”.

- Account lockout / login attempt throttling
  - Use Redis or Mongo to track failed login attempts.
  - Temporarily block login after N failures.
- Audit logging
  - Record sensitive actions:
    - Role changes.
    - User updates/deletes.
    - Product admin changes.
  - Store in an audit_logs collection.
- Password reset flow
  - Issue time-limited, single-use reset tokens.
  - Store in DB with expiry and used flag.
- Input validation
  - Use validator to validate payloads (length, format, required fields).
  - Respond with clear 400 errors.

---

## 6. Concurrency & background processing

Goal: show comfort with goroutines, channels, and asynchronous work.

- Background jobs for non-critical tasks
  - E.g. send emails or notifications after registration.
  - Options:
    - In-process worker pool (goroutines + channels).
    - Redis lists/streams + separate worker process.
- Idempotent operations
  - Add an idempotency key header for POST requests that create resources.
  - Store idempotency keys and results in Redis.
  - Replay the same response if the same key is used again within a window.

---

## 7. Advanced data design & transactional behavior

Goal: show you understand data modeling and consistency.

- Mongo transactions
  - If you add modules like orders:
    - Deduct stock from products and create an order in a single transaction.
- Indexes and performance
  - Define explicit Mongo indexes:
    - Email (unique).
    - Role.
    - Deleted + createdAt for queries.
  - Document where indexes are assumed.

---

## 8. Testing & CI

Goal: seniors don’t ship untested code.

- Unit tests
  - For service layer (auth, user, product).
  - Mock repositories via interfaces.
- Integration tests
  - Spin up Mongo in tests (e.g. Testcontainers) and hit real endpoints with httptest.
- GitHub Actions
  - At minimum:
    - go test ./...
    - go vet ./...
  - Optionally:
    - golangci-lint run if you add linting.

---

## 9. Bigger system design additions

Goal: move from CRUD API to small system design.

- New domain modules
  - E.g. orders or payments:
    - Model users placing orders for products.
    - Handle status transitions (pending, paid, canceled).
    - Think about idempotency, concurrency, and isolation.
- Message queue integration
  - Use NATS, Kafka, or Redis Streams.
  - Publish events like UserCreated, ProductCreated, OrderPlaced.
  - Create consumers that react (emails, projections, analytics).

---

## Recommended next steps (for this project)

The next two enhancements that give the biggest “senior” signal:

1. Redis-backed rate limiting + login throttling
   - Implement a middleware that limits requests per IP/user and specifically throttles /auth/login.
   - Use Redis for distributed counters and expose configuration via env.

2. Structured logging + metrics (Prometheus)
   - Introduce a structured logger and a metrics endpoint.
   - Instrument the HTTP layer and database calls so the service is observable.

These are the pieces we will tackle first, one by one, building on the existing codebase.

