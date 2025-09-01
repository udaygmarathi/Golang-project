# Food Order Tracker

A containerized example **Online Food Delivery Order Tracking Service** using:

- Go + Fiber + GORM
- PostgreSQL (persistence)
- Kafka (event streaming)
- Prometheus (metrics)
- Goroutines & Channels (concurrency)
- Unit tests (quality)
- Docker Compose (all components in containers)

## Features
- `POST /orders` to create an order (status starts as `PLACED`).
- Automatic lifecycle progression: `PLACED → PREPARING → COOKING → OUT_FOR_DELIVERY → DELIVERED` with simulated delays.
- Immutable event timeline in Postgres (`order_events` table).
- Kafka producer sends `order-created` to topic `orders.v1`.
- Kafka consumer upserts orders (idempotent).
- `/metrics` exposes Prometheus format metrics.
- Graceful shutdown.

## Quick Start

> Prereqs: Docker Desktop or Podman, and `docker compose` (or `podman-compose`).

```bash
# 1) Clone or unzip this repo and cd into it
cp .env.example .env

# 2) Start the full stack
docker compose up -d --build

# 3) Check health
curl http://localhost:8080/healthz

# 4) Create an order
curl -X POST http://localhost:8080/orders \
  -H "content-type: application/json" \
  -d '{"customer_name":"Alice","address":"221B Baker St","item":"pizza","size":"medium"}'

# 5) Fetch order (replace ORDER_ID)
curl http://localhost:8080/orders/ORDER_ID

# 6) List recent orders
curl "http://localhost:8080/orders?status=COOKING&limit=5"

# 7) Prometheus (scrapes app:/metrics)
open http://localhost:9090

# 8) Kafka UI
open http://localhost:8081
```

Stop:
```bash
docker compose down
```

Data persists in the `pgdata` named volume.

## Env Vars

See `.env.example` for all runtime variables. This app reads from environment.

## Development (optional)
If you want to run the app locally (outside containers), set a valid `PG_DSN` and `KAFKA_BROKERS` pointing to your running services.

```bash
go mod tidy
go run ./cmd/server
```

---

## API

### POST /orders
Request:
```json
{ "customer_name":"...", "address":"...", "item":"pizza|burger|sandwich", "size":"small|medium|large" }
```
Response `201`:
```json
{ "order_id":"ORD-..." }
```

### GET /orders/:order_id
Response `200`:
```json
{
  "order": { ... },
  "events": [ ... ]
}
```

### GET /orders?status=...&limit=...
Response `200`:
```json
[ { ... }, ... ]
```

### GET /healthz
```json
{"status":"ok"}
```

### GET /metrics
Prometheus exposition.

---

## Notes
- GORM auto-migrates tables on boot. SQL migrations are included under `/migrations` as reference.
- Status delays are configurable via env (`STATUS_STEP_MS`).

