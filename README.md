# metrics-aggregation-api

Golang HTTP service for ingesting events and aggregating metrics, with Redis, ClickHouse and Traefik.

## Prerequisites

- Docker and Docker Compose

## Running the stack

> If you are using Windows, make sure you are enabled Docker with WSL2 based engine in general settings.

From the repository root:

```sh
docker compose up --build
```

This will start the following services:
- server: Golang HTTP service
- redis: Redis for buffering/queues
- clickhouse: ClickHouse for analytics storage
- traefik: Reverse proxy routing HTTP traffic to the API

## Endpoints

Once the stack is up, access the API through Traefik:

- Health check: `GET http://localhost/health`
- Events ingest: `POST http://localhost/events`
- Events ingest (bulk): `POST http://localhost/events/bulk` (TODO)
- Aggregated metrics: `GET http://localhost/metrics`

- The Traefik dashboard is available at `http://localhost:8080`

## Configuration

The API reads configuration from environment variables (with sensible defaults):

- `REDIS_ADDR` (default in Docker: `redis:6379`)
- `CLICKHOUSE_ADDR` (required, default in Docker: `clickhouse:9000`)
- `CLICKHOUSE_DB` (required, default in Docker: `metrics`)
- `CLICKHOUSE_USER` (required, default in Docker: `default`)
- `CLICKHOUSE_PASS` (required, default in Docker: `password`)

These are wired in `docker-compose.yml` so the containers can talk to each other on the shared `metrics_network` network.

## Migrations

```bash
migrate -database "clickhouse://localhost:9000/metrics?username=default&password=password&x-multi-statement=true" -path database/migrations up
```
