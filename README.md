# Concurrency Learning Project: Cinema Ticket Booking

## Overview

This is a Go learning project focused on concurrency and distributed seat booking behavior. It demonstrates a ticketing workflow with temporary seat holds, booking confirmation, hold release, and Redis-based concurrent access control.

It includes:
- a browser UI served from the app
- a REST API for movie and seat operations
- Redis-backed hold storage for production-style behavior
- Docker and Kubernetes deployment support

## UI preview

![Cinema booking UI preview](ui-screenshot.png)

## Key features

- Movie list and seat map UI
- Temporary seat hold with TTL expiry
- Booking confirmation endpoint
- Hold release endpoint
- Health check endpoint
- Local development support via Docker Compose

## Technology stack

- Go 1.25
- `github.com/go-chi/chi/v5` for routing
- Redis for seat hold persistence
- Docker / Docker Compose for local deployment
- Kubernetes manifests for cluster deployment

## Architecture

```mermaid
flowchart LR
  Browser -->|HTTP| App[Go Cinema Booking API]
  App -->|reads/writes| Redis[Redis / ElastiCache]
  App -->|serves| Static[static/index.html]
  subgraph Local/Kubernetes
    App
    Redis
  end
```

### Main components

- `cmd/main.go` — starts the HTTP server and configures routes
- `internal/booking` — booking domain, service, and storage abstractions
- `internal/adapters/redis` — Redis client setup
- `internal/utils` — JSON helper functions

## Run locally

### Prerequisites

- Go installed
- Docker Desktop installed
- Redis available locally or via Docker

### Run with Go and local Redis

```powershell
cd d:\2026\Golang\Projects\cinema-ticket-booking
go mod tidy
go run ./cmd
```

Visit:
- `http://localhost:8080/` for the UI
- `http://localhost:8080/movies` for the movie API

### Run with Docker Compose

```powershell
docker compose up --build
```

Visit:
- `http://localhost:8080/` — app UI
- `http://localhost:8081/` — Redis Commander

### Helpful note

The app uses `REDIS_ADDR=redis:6379` inside Docker Compose, so the service connects to Redis by container name.

## Production deployment

### Build the Docker image

```bash
docker build -t cinema-app:latest .
```

### Deploy to Kubernetes

```bash
kubectl apply -f deploy/k8s/manifest.yaml
```

### Production considerations

- Use managed Redis for reliability
- Add a load balancer or API gateway
- Add TLS, monitoring, and observability
- Add readiness and liveness probes

## API overview

- `GET /movies`
- `GET /movies/{movieID}/seats`
- `POST /movies/{movieID}/seats/{seatID}/hold`
- `PUT /sessions/{sessionID}/confirm`
- `DELETE /sessions/{sessionID}`
- `GET /healthz`

## Testing

```powershell
go test ./...
```

## Future improvements

- Add authentication and user sessions
- Add seat recommendation or smart seat suggestion
