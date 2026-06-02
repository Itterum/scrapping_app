# Scraper Platform

MVP platform for running browser-oriented scraping jobs through a small event-driven pipeline.

The current goal is a working local development loop, not production hardening. Go services own orchestration, persistence, Kafka I/O, and result processing. The Bun worker owns only job execution and raw page extraction behind a `BrowserRunner` interface.

## Architecture

```text
Go API
  -> MongoDB
  -> Go Scheduler
  -> Kafka parse.jobs
  -> Bun Worker
  -> Kafka parse.results
  -> Go Result Processor
  -> MongoDB results
```

## Services

- `api`: HTTP API for sources, jobs, runs, results, health, and Swagger docs.
- `scheduler`: reads enabled sources from MongoDB every 60 seconds and publishes demo jobs to Kafka.
- `mochi-worker`: consumes `parse.jobs`, fetches page HTML, extracts `title`, `htmlLength`, and `timestamp`, then publishes `parse.results`.
- `result-processor`: consumes `parse.results`, validates messages, upserts results into MongoDB, and updates jobs/runs.
- `mongodb`: persistent storage for sources, jobs, runs, results, and errors.
- `kafka`: message bus for scrape jobs and results.
- `redis`: included for future locks/rate limits.
- `minio`: included for future artifacts.
- `kafka-ui`: local Kafka inspection UI.

## Repository Layout

```text
contracts/proto/                 Protobuf message contracts
docs/architecture.md             Architecture notes
docs/openapi.yaml                OpenAPI spec copy
services/api/                    Go API service
services/scheduler/              Go scheduler service
services/result-processor/       Go result processor
services/mochi-worker/           Bun TypeScript worker
docker-compose.yml               Local stack for Docker or Podman Compose
```

## API Docs

After the API is running:

- Swagger UI: http://localhost:8080/docs
- OpenAPI YAML: http://localhost:8080/openapi.yaml

The OpenAPI source served by the API is embedded from `services/api/internal/http/openapi.yaml`. A copy is also kept at `docs/openapi.yaml` for repo-level documentation.

## Run With Docker Compose

```bash
docker compose up --build -d
```

Stop:

```bash
docker compose down
```

## Run With Podman

Podman needs an external Compose provider. If `podman compose version` says no provider was found, install one:

```bash
sudo apt-get install podman-compose
```

Then run:

```bash
podman-compose up --build -d
```

If you are using the temporary user-local provider extracted during setup, run:

```bash
PYTHONPATH=/tmp/podman-compose-root/usr/lib/python3/dist-packages /tmp/podman-compose-root/usr/bin/podman-compose up --build -d
```

Stop:

```bash
podman-compose down
```

or with the temporary provider:

```bash
PYTHONPATH=/tmp/podman-compose-root/usr/lib/python3/dist-packages /tmp/podman-compose-root/usr/bin/podman-compose down
```

## Ports

- API: http://localhost:8080
- Swagger UI: http://localhost:8080/docs
- Kafka UI: http://localhost:8085
- MongoDB: `localhost:27017`
- Redis: `localhost:6379`
- MinIO API: http://localhost:9000
- MinIO Console: http://localhost:9001

MinIO local credentials:

```text
admin / password123
```

## API Endpoints

- `GET /health`
- `GET /docs`
- `GET /openapi.yaml`
- `POST /sources`
- `GET /sources`
- `POST /jobs`
- `GET /jobs`
- `GET /runs/:id`
- `GET /results`

## Smoke Test

Check API health:

```bash
curl http://localhost:8080/health
```

Create a demo source:

```bash
curl -X POST http://localhost:8080/sources \
  -H "Content-Type: application/json" \
  -d '{
    "id": "source_demo",
    "name": "Demo Source",
    "baseUrl": "https://example.com",
    "type": "browser",
    "enabled": true,
    "schedule": "*/1 * * * *",
    "parserScript": "demo_parser",
    "concurrency": 1,
    "rateLimitPerMinute": 10
  }'
```

Wait up to 60 seconds for the scheduler tick, then inspect jobs and results:

```bash
curl http://localhost:8080/jobs
curl http://localhost:8080/results
```

Expected result data includes:

```json
{
  "title": "Example Domain",
  "htmlLength": 528,
  "url": "https://example.com"
}
```

You can also publish a manual job immediately:

```bash
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "sourceId": "source_demo",
    "url": "https://example.com"
  }'
```

## Kafka Topics

- `parse.jobs`
- `parse.results`
- `parse.errors`
- `parse.dead`

Kafka UI is available at http://localhost:8085.

## MongoDB Collections

- `sources`
- `jobs`
- `job_runs`
- `results`
- `errors`

Inspect MongoDB with Docker:

```bash
docker compose exec mongodb mongosh scraper
db.results.find().pretty()
```

Inspect MongoDB with Podman:

```bash
podman exec -it scraping_app_mongodb_1 mongosh scraper
db.results.find().pretty()
```

## Local Development

Run Go tests:

```bash
cd services/api && GOCACHE=/tmp/go-build-cache GOMODCACHE=/tmp/go-mod-cache go test ./...
cd ../scheduler && GOCACHE=/tmp/go-build-cache GOMODCACHE=/tmp/go-mod-cache go test ./...
cd ../result-processor && GOCACHE=/tmp/go-build-cache GOMODCACHE=/tmp/go-mod-cache go test ./...
```

Run Bun typecheck:

```bash
cd services/mochi-worker
bun install
bun run typecheck
```

If `bun` is installed in the default location but not in `PATH`, use:

```bash
/home/itterum/.bun/bin/bun run typecheck
```

## Configuration

Services use environment variables from `docker-compose.yml`.

Common variables:

- `HTTP_ADDR`
- `MONGO_URI`
- `MONGO_DATABASE`
- `KAFKA_BROKERS`
- `SCHEDULER_INTERVAL`
- `BROWSER_RUNNER`

Worker runner options:

- `BROWSER_RUNNER=fetch`: fetches real HTML and runs the demo parser.
- `BROWSER_RUNNER=mock`: returns deterministic demo HTML.

Available parser scripts:

- `demo_parser`: extracts `url`, page `<title>`, `timestamp`, and `htmlLength`.
- `hacker_news_front_page`: extracts Hacker News front-page stories with `hnId`, `rank`, `title`, `url`, `points`, `author`, and `comments`.

Create a Hacker News source:

```bash
curl -X POST http://localhost:8080/sources \
  -H "Content-Type: application/json" \
  -d '{
    "id": "source_hacker_news",
    "name": "Hacker News Front Page",
    "baseUrl": "https://news.ycombinator.com/",
    "type": "browser",
    "enabled": true,
    "schedule": "*/1 * * * *",
    "parserScript": "hacker_news_front_page",
    "concurrency": 1,
    "rateLimitPerMinute": 10
  }'
```

## MVP Stubs

- Real Mochi.js browser automation is not wired yet. The worker has a `BrowserRunner` interface and currently uses `fetch` or `mock`.
- Redis is not yet used for locks or rate limits.
- MinIO is not yet used for snapshots/screenshots/HAR files.
- Protobuf contracts exist, but generated Go/TypeScript types are not connected yet.
- Observability is limited to structured logs and health checks.

## Podman Notes

This compose file uses fully qualified image names such as `docker.io/library/mongo:7` because some Podman installations do not resolve short names.

If a previous failed run leaves stale containers, remove only this stack's containers:

```bash
podman rm -f \
  scraping_app_api_1 \
  scraping_app_scheduler_1 \
  scraping_app_result-processor_1 \
  scraping_app_mochi-worker_1 \
  scraping_app_kafka-ui_1 \
  scraping_app_minio_1 \
  scraping_app_kafka_1 \
  scraping_app_redis_1 \
  scraping_app_mongodb_1
```

Volumes are not removed by that command.

## Next Steps

1. Replace the fetch runner with a real Mochi.js browser runner.
2. Add retry republishing from `parse.errors` to `parse.jobs`.
3. Store HTML snapshots and debug artifacts in MinIO.
4. Add Redis locks and source/domain rate limits.
5. Generate Go and TypeScript types from protobuf contracts.
6. Add `/metrics` and Prometheus instrumentation.
