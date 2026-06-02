# AGENTS.md

## Project: Scraper Platform

This repository contains a modular scraping platform based on:

- **Go** — control plane, API, scheduler, consumers, processors, storage logic.
- **Mochi.js + Bun** — browser automation workers.
- **MongoDB** — persistent storage for sources, jobs, runs, results, parser configs, errors.
- **Kafka** — event bus and task queue.
- **Redis** — distributed locks, rate limits, temporary state, deduplication cache.
- **MinIO / S3-compatible storage** — HTML snapshots, screenshots, HAR files, raw dumps.
- **Docker Compose** — local development environment.
- **OpenTelemetry / Prometheus / Grafana** — observability.

The goal is to build a reliable, scalable scraping pipeline where Go services orchestrate work and Mochi.js workers execute browser-based parsing tasks.

---

## High-level Architecture

```text
Admin/API Dashboard
        |
        v
Go API / Control Plane
        |
        +--> MongoDB
        |
        +--> Kafka parse.jobs
                   |
                   v
           Bun Mochi Worker Pool
                   |
                   v
           Kafka parse.results / parse.errors
                   |
                   v
           Go Result Processor
                   |
                   v
                MongoDB
```

### Responsibility Split

Keep these responsibilities strictly separated:

```text
Go = orchestration, API, scheduling, validation, Kafka consumers/producers, storage, observability
Mochi.js = browser automation only
Kafka = queue/event transport
MongoDB = persistent state and results
Redis = locks, rate limits, temporary state
MinIO/S3 = large artifacts and debug snapshots
```

Do **not** put business logic, deduplication, storage rules, or result normalization inside Mochi workers unless absolutely necessary.

---

## Core Services

### 1. Go API Service

Responsible for:

- Managing sources.
- Creating jobs and runs.
- Reading statuses.
- Managing parser configs.
- Managing proxy/browser profiles.
- Exposing results.
- Exposing health checks and metrics.

Suggested endpoints:

```text
POST   /sources
GET    /sources
GET    /sources/:id
PATCH  /sources/:id

POST   /jobs
GET    /jobs/:id

POST   /runs
GET    /runs/:id
GET    /runs/:id/jobs

GET    /results
GET    /results/:id

POST   /parser-scripts
GET    /parser-scripts

GET    /health
GET    /metrics
```

### 2. Go Scheduler

Responsible for:

- Reading enabled sources from MongoDB.
- Creating scheduled runs.
- Splitting runs into jobs.
- Publishing jobs into Kafka topic `parse.jobs`.
- Respecting source-level concurrency and rate limits.

Use cron-like scheduling, for example with `robfig/cron`.

### 3. Bun Mochi Worker

Responsible for:

- Consuming `parse.jobs`.
- Launching Mochi browser sessions.
- Opening pages.
- Executing parser scripts.
- Producing raw parse results to `parse.results`.
- Producing failures to `parse.errors`.
- Saving large artifacts to MinIO/S3.

The worker must remain mostly stateless. Persistent state belongs in MongoDB, Redis, Kafka, or object storage.

### 4. Go Result Processor

Responsible for:

- Consuming `parse.results`.
- Validating raw results.
- Normalizing data.
- Deduplicating entities.
- Computing content hashes.
- Upserting results into MongoDB.
- Updating job/run statuses.
- Publishing `data.changed` events when useful.

### 5. Optional Go HTTP Worker

Use a separate lightweight Go worker for pages that do not require a real browser.

Suggested topics:

```text
parse.jobs.http
parse.jobs.browser
```

HTTP worker should be preferred for static pages because it is cheaper and faster than browser automation.

---

## Kafka Topics

Minimum topics:

```text
parse.jobs       # tasks to execute
parse.results    # successful raw results
parse.errors     # failed jobs
parse.dead       # dead-letter queue after retry exhaustion
parse.events     # internal system events
data.changed     # normalized data changes
```

Optional split for scaling:

```text
parse.jobs.browser
parse.jobs.http
parse.jobs.priority
parse.results.raw
parse.results.normalized
```

### Kafka Message Rules

Every message must contain:

- `jobId`
- `runId`
- `sourceId`
- `createdAt`
- `attempt`
- `maxAttempts`
- `traceId` if tracing is enabled

Do not rely on implicit state hidden inside workers.

---

## Example Parse Job Message

```json
{
  "jobId": "job_123",
  "runId": "run_456",
  "sourceId": "source_ozon",
  "url": "https://example.com/catalog?page=1",
  "jobType": "browser",
  "parserScript": "ozon_category_v1",
  "profileId": "linux-chrome-stable",
  "proxyId": "proxy_pool_residential_1",
  "attempt": 1,
  "maxAttempts": 3,
  "createdAt": "2026-06-01T19:00:00Z"
}
```

---

## Example Parse Result Message

```json
{
  "jobId": "job_123",
  "runId": "run_456",
  "sourceId": "source_ozon",
  "url": "https://example.com/catalog?page=1",
  "status": "success",
  "data": [
    {
      "externalId": "product_1",
      "title": "Product title",
      "price": 1999,
      "currency": "MDL",
      "url": "https://example.com/product/1"
    }
  ],
  "artifacts": {
    "htmlSnapshotId": "snapshot_789",
    "screenshotId": null,
    "harId": null
  },
  "finishedAt": "2026-06-01T19:01:20Z"
}
```

---

## MongoDB Collections

Use these collections as the base model:

```text
sources
jobs
job_runs
results
parser_scripts
browser_profiles
proxy_profiles
snapshots
errors
```

### `sources`

```json
{
  "_id": "source_ozon",
  "name": "Ozon category parser",
  "baseUrl": "https://example.com/catalog",
  "type": "browser",
  "enabled": true,
  "schedule": "*/30 * * * *",
  "parserScript": "ozon_category_v1",
  "concurrency": 3,
  "rateLimitPerMinute": 20,
  "createdAt": "2026-06-01T19:00:00Z",
  "updatedAt": "2026-06-01T19:00:00Z"
}
```

### `job_runs`

```json
{
  "_id": "run_456",
  "sourceId": "source_ozon",
  "status": "running",
  "totalJobs": 120,
  "success": 93,
  "failed": 4,
  "pending": 23,
  "startedAt": "2026-06-01T19:00:00Z",
  "finishedAt": null
}
```

### `results`

```json
{
  "_id": "source_ozon:product_1",
  "sourceId": "source_ozon",
  "externalId": "product_1",
  "title": "Product title",
  "price": 1999,
  "currency": "MDL",
  "url": "https://example.com/product/1",
  "firstSeenAt": "2026-06-01T19:00:00Z",
  "lastSeenAt": "2026-06-01T19:00:00Z",
  "hash": "abc123",
  "raw": {}
}
```

---

## Suggested Repository Structure

```text
scraper-platform/
  apps/
    admin-web/

  services/
    api/
      cmd/api/
      internal/
        sources/
        jobs/
        runs/
        results/
        parser_scripts/
        kafka/
        mongo/
        httpserver/
        config/

    scheduler/
      cmd/scheduler/
      internal/
        scheduler/
        kafka/
        mongo/
        config/

    result-processor/
      cmd/result-processor/
      internal/
        processor/
        kafka/
        mongo/
        normalize/
        dedup/
        config/

    http-worker/
      cmd/http-worker/
      internal/
        worker/
        kafka/
        fetcher/
        config/

    mochi-worker/
      src/
        main.ts
        kafka/
        browser/
        parsers/
        storage/
        contracts/
        config/

  contracts/
    proto/
      parse_job.proto
      parse_result.proto
      parse_error.proto

  deployments/
    docker-compose.yml
    k8s/

  libs/
    go/
    ts/

  docs/
    architecture.md

  AGENTS.md
```

---

## Go Coding Rules

Use idiomatic Go.

Preferred libraries:

```text
HTTP router:       chi, echo, or fiber
Kafka:            segmentio/kafka-go
MongoDB:          official mongo-driver
Redis:            go-redis
Scheduler:        robfig/cron
Logging:          slog or zap
Tracing:          OpenTelemetry
Config:           envconfig, viper, or clean custom env parser
```

Rules:

1. Keep `cmd/` thin.
2. Put business logic inside `internal/` packages.
3. Do not import infrastructure packages directly into domain logic when avoidable.
4. Use context-aware functions.
5. Always pass `context.Context` to MongoDB, Kafka, Redis, and HTTP calls.
6. Use structured logging.
7. Use deterministic IDs where useful, for example `sourceId:externalId` for result documents.
8. Do not swallow errors.
9. Wrap errors with useful context.
10. Add unit tests for normalization, deduplication, status transitions, retry logic.

Example Go function style:

```go
func (p *Processor) HandleParseResult(ctx context.Context, msg ParseResult) error {
    if err := p.validator.Validate(msg); err != nil {
        return fmt.Errorf("validate parse result: %w", err)
    }

    normalized, err := p.normalizer.Normalize(ctx, msg)
    if err != nil {
        return fmt.Errorf("normalize parse result: %w", err)
    }

    if err := p.store.UpsertResults(ctx, normalized); err != nil {
        return fmt.Errorf("upsert results: %w", err)
    }

    return nil
}
```

---

## TypeScript / Bun / Mochi Worker Rules

The Mochi worker must:

1. Consume tasks from Kafka.
2. Start/reuse browser sessions.
3. Execute only parser-related browser automation.
4. Return raw structured data.
5. Upload large artifacts to object storage.
6. Avoid direct writes to MongoDB unless there is a strong reason.
7. Respect timeout, retry, proxy, and rate limit policies.
8. Log every job with `jobId`, `runId`, `sourceId`, `url`, and `attempt`.

Suggested parser interface:

```ts
export interface ParserScript<TOutput = unknown> {
  name: string;
  version: string;

  prepare?(ctx: ParserContext): Promise<void>;
  extract(ctx: ParserContext): Promise<TOutput>;
  nextPages?(ctx: ParserContext): Promise<string[]>;
}
```

Suggested parser context:

```ts
export interface ParserContext {
  jobId: string;
  runId: string;
  sourceId: string;
  url: string;
  page: unknown;
  logger: Logger;
  artifacts: ArtifactStorage;
}
```

Parser scripts should not contain Kafka, MongoDB, or Redis code.

---

## Retry Policy

Classify errors as either temporary or permanent.

Temporary errors:

```text
timeout
network error
proxy failed
browser crashed
captcha or temporary block
Kafka temporary failure
Mongo temporary failure
```

Permanent errors:

```text
invalid URL
unsupported page
parser script missing
invalid parser config
schema validation failed
selector permanently missing after parser version update
```

Rules:

1. Retry temporary errors up to `maxAttempts`.
2. Increment `attempt` on every retry.
3. Send exhausted jobs to `parse.dead`.
4. Send structured error details to `parse.errors`.
5. Do not infinite-loop failed jobs.

---

## Rate Limits and Locks

Use Redis for:

```text
lock:url:<url>
lock:source:<sourceId>
rate:source:<sourceId>
rate:domain:<domain>
dedup:job:<sourceId>:<urlHash>
```

Example lock:

```text
SET lock:url:https://example.com/product/1 run_456 NX EX 300
```

Workers must respect:

- source-level concurrency;
- domain-level rate limits;
- proxy-level health status;
- browser session limits.

---

## Object Storage Rules

Do not store large HTML, screenshots, HAR files, or raw dumps directly inside MongoDB.

Use MinIO/S3 for:

```text
HTML snapshots
screenshots
HAR files
raw JSON dumps
debug traces
```

MongoDB should store only metadata and object storage references.

Example:

```json
{
  "snapshotId": "snapshot_789",
  "storageUrl": "s3://scraper-snapshots/2026/06/01/run_456/page_1.html",
  "contentType": "text/html",
  "createdAt": "2026-06-01T19:01:20Z"
}
```

---

## Observability Requirements

Every service must expose:

```text
/health
/metrics
```

Minimum metrics:

```text
jobs_total
jobs_success_total
jobs_failed_total
worker_duration_seconds
captcha_detected_total
proxy_ban_total
kafka_lag
mongodb_write_duration_seconds
redis_lock_failures_total
```

Logs must be structured and include:

```text
service
jobId
runId
sourceId
url
attempt
traceId
errorType
```

---

## Docker Compose Development Environment

The local development setup should include:

```text
mongodb
redis
kafka
kafka-ui
minio
api
scheduler
result-processor
mochi-worker
```

Add `http-worker` later if needed.

---

## Implementation Phases

### Phase 1: MVP

Build:

1. `docker-compose.yml`
2. Go API service with health check.
3. MongoDB connection.
4. Kafka connection.
5. Source model.
6. Job/run model.
7. Scheduler that publishes simple jobs.
8. Mochi worker that consumes one job and returns mock or real parsed data.
9. Result processor that saves results to MongoDB.
10. Kafka UI for debugging.

Success criteria:

```text
A source can be created.
A run can be started.
Jobs are published to Kafka.
Mochi worker consumes jobs.
Results are published to Kafka.
Result processor saves results into MongoDB.
Run status is updated.
```

### Phase 2: Reliability

Add:

1. Retry policy.
2. Dead-letter queue.
3. Redis locks.
4. Rate limits.
5. Structured error events.
6. Worker timeouts.
7. Artifacts in MinIO.

### Phase 3: Contracts

Add:

1. Protobuf contracts.
2. Generated Go types.
3. Generated TypeScript types.
4. Schema validation.
5. Contract tests.

Recommended tool: `buf`.

### Phase 4: Observability

Add:

1. OpenTelemetry tracing.
2. Prometheus metrics.
3. Grafana dashboard.
4. Kafka lag monitoring.
5. Worker performance metrics.

### Phase 5: Scaling

Add:

1. Browser worker pool.
2. HTTP worker.
3. Proxy manager.
4. Browser profile manager.
5. Kubernetes deployment manifests.

---

## What Codex Should Do When Implementing

When asked to implement a task:

1. Inspect the existing repository structure first.
2. Preserve the architecture boundaries from this file.
3. Prefer small, focused changes.
4. Add tests when touching business logic.
5. Update documentation if behavior changes.
6. Avoid adding unnecessary frameworks.
7. Keep Docker Compose working.
8. Do not hardcode secrets.
9. Use environment variables for configuration.
10. Make services runnable locally.

---

## What Codex Should Check During Review

When reviewing implementation, verify:

1. Mochi worker does not own business logic.
2. Go services do not perform browser automation directly.
3. Kafka messages include required metadata.
4. MongoDB writes are idempotent where needed.
5. Result upsert logic prevents duplicates.
6. Retry policy cannot create infinite retries.
7. Errors are classified and observable.
8. Large artifacts are not stored in MongoDB.
9. Services have `/health` and `/metrics`.
10. Configuration comes from environment variables.
11. Tests cover normalization and retry logic.
12. Docker Compose starts all required local dependencies.

---

## Configuration Rules

Use environment variables.

Example names:

```text
APP_ENV=local
SERVICE_NAME=api
HTTP_ADDR=:8080
MONGO_URI=mongodb://mongodb:27017
MONGO_DATABASE=scraper
KAFKA_BROKERS=kafka:9092
REDIS_ADDR=redis:6379
S3_ENDPOINT=http://minio:9000
S3_ACCESS_KEY=admin
S3_SECRET_KEY=password123
S3_BUCKET=scraper-artifacts
LOG_LEVEL=debug
OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4317
```

Do not commit real credentials.

---

## Naming Conventions

Use these names consistently:

```text
source      = configured scraping source
job         = one unit of scraping work
run         = batch/execution instance for source/jobs
worker      = service that executes jobs
result      = extracted data
artifact    = snapshot/screenshot/HAR/raw debug file
processor   = service that consumes and transforms results
```

Kafka topics:

```text
parse.jobs
parse.results
parse.errors
parse.dead
parse.events
data.changed
```

MongoDB collections:

```text
sources
jobs
job_runs
results
parser_scripts
browser_profiles
proxy_profiles
snapshots
errors
```

---

## Non-goals for MVP

Do not implement these in the first MVP unless explicitly requested:

```text
Kubernetes
complex admin UI
multi-tenant authorization
advanced proxy scoring
machine learning
distributed browser farms
full schema registry infrastructure
billing
notifications
```

Focus on a working end-to-end pipeline first.

---

## Quality Bar

A change is acceptable only if:

1. It keeps services independently runnable.
2. It does not mix browser automation with backend business logic.
3. It has clear error handling.
4. It can be tested locally through Docker Compose.
5. It follows the data flow:

```text
API/Scheduler -> Kafka -> Worker -> Kafka -> Processor -> MongoDB
```

---

## Preferred First Task for Codex

If no specific implementation task is provided, start by creating the project skeleton:

```text
scraper-platform/
  services/api
  services/scheduler
  services/result-processor
  services/mochi-worker
  deployments/docker-compose.yml
  contracts/proto
  docs/architecture.md
```

Then implement:

```text
1. Docker Compose with MongoDB, Redis, Kafka, Kafka UI, MinIO.
2. Go API `/health` endpoint.
3. Kafka producer from API or scheduler.
4. Mochi worker Kafka consumer with placeholder parser.
5. Go result processor Kafka consumer that writes to MongoDB.
```

