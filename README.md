# GoMicroservices

A production-grade microservices backend for a mock rideshare platform, built with Go. Designed to simulate the core infrastructure behind apps like Uber by handling user authentication, ride lifecycle management, and real-time notifications across three independently deployable services.

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                      Client / API                       │
└───────────┬─────────────────┬───────────────────────────┘
            │                 │                 │
    ┌───────▼──────┐  ┌───────▼──────┐  ┌──────▼──────────┐
    │ auth-service │  │ ride-service │  │notification-svc │
    │   :8081      │  │   :8082      │  │    :8083        │
    └───────┬──────┘  └───────┬──────┘  └──────┬──────────┘
            │                 │                 │
    ┌───────▼─────────────────▼─────────────────▼──────────┐
    │              PostgreSQL  +  Redis                     │
    │         (persistent storage + session cache)         │
    └──────────────────────────────────────────────────────┘
```

### Services

| Service                | Port   | Responsibility                                                      |
| ---------------------- | ------ | ------------------------------------------------------------------- |
| `auth-service`         | `8081` | JWT-based registration, login, token validation                     |
| `ride-service`         | `8082` | Ride request, driver matching, status transitions, fare calculation |
| `notification-service` | `8083` | Event-driven notifications on ride state changes                    |

### Tech Stack

- **Go** — all service logic and REST API handlers
- **PostgreSQL 16** — primary datastore with connection pooling
- **Redis 7** — session caching and fast token lookups
- **Docker + Docker Compose** — containerized local environment
- **Kubernetes** — production-grade orchestration with manifests in `/k8s`
- **GitHub Actions** — CI/CD pipelines with automated testing, build, and rollback

---

## Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- [Go 1.21+](https://go.dev/dl/) (for local development only)
- `curl` or any REST client for testing

### Run with Docker Compose

```bash
# Clone the repo
git clone https://github.com/artiomcovali/GoMicroservices.git
cd GoMicroservices

# Build and start all services
docker-compose up --build -d
```

This spins up PostgreSQL, Redis, and all three Go services. Health checks are configured so services wait for their dependencies before starting.

Verify everything is running:

```bash
docker-compose ps
```

To tail logs across all services:

```bash
docker-compose logs -f
```

To stop everything:

```bash
docker-compose down
```

### Run with Kubernetes

```bash
# Apply all manifests
kubectl apply -f k8s/

# Check pod status
kubectl get pods

# Port-forward a service for local testing
kubectl port-forward svc/auth-service 8081:8081
```

---

## API Walkthrough

Below is a full end-to-end flow simulating a real rideshare session.

### 1. Register a Rider

```bash
curl -X POST http://localhost:8081/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"rider@test.com","password":"pass123","name":"John","role":"rider"}'
```

### 2. Register a Driver

```bash
curl -X POST http://localhost:8081/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"driver@test.com","password":"pass123","name":"Jane","role":"driver"}'
```

### 3. Log In (get JWT tokens)

```bash
# Rider login
curl -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"rider@test.com","password":"pass123"}'

# Driver login
curl -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"driver@test.com","password":"pass123"}'
```

Save the returned `token` values — you'll use them as `RIDER_TOKEN` and `DRIVER_TOKEN` below.

### 4. Request a Ride

```bash
curl -X POST http://localhost:8082/api/rides \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <RIDER_TOKEN>" \
  -d '{
    "pickup_lat": 40.7128,
    "pickup_lng": -74.0060,
    "dropoff_lat": 40.7580,
    "dropoff_lng": -73.9855
  }'
```

Note the `id` field in the response — this is your `RIDE_ID`.

### 5. Driver Accepts the Ride

```bash
curl -X POST http://localhost:8082/api/rides/<RIDE_ID>/accept \
  -H "Authorization: Bearer <DRIVER_TOKEN>"
```

### 6. Start the Ride

```bash
curl -X PATCH http://localhost:8082/api/rides/<RIDE_ID>/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <DRIVER_TOKEN>" \
  -d '{"status":"in_progress"}'
```

### 7. Complete the Ride

```bash
curl -X PATCH http://localhost:8082/api/rides/<RIDE_ID>/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <DRIVER_TOKEN>" \
  -d '{"status":"completed"}'
```

The response includes a calculated fare based on the geodesic distance between pickup and dropoff coordinates.

### 8. Check Notifications

```bash
curl http://localhost:8083/api/notifications \
  -H "Authorization: Bearer <RIDER_TOKEN>"
```

---

## Project Structure

```
GoMicroservices/
├── cmd/                    # Service entrypoints (main.go per service)
├── internal/               # Business logic, handlers, DB layer
├── docker/                 # Per-service Dockerfiles
├── k8s/                    # Kubernetes manifests (deployments, services, configmaps)
├── .github/workflows/      # GitHub Actions CI/CD pipelines
├── docker-compose.yml      # Local dev environment
├── Makefile                # Common dev shortcuts
├── go.mod / go.sum         # Module dependencies
```

---

## CI/CD

GitHub Actions pipelines run on every push and pull request:

- **Build** — compiles all three services and validates Docker images
- **Test** — runs integration tests against a live Postgres + Redis instance
- **Deploy** — applies updated Kubernetes manifests on merge to `main`
- **Rollback** — previous deployment is preserved and can be restored on failure

---

## Development

```bash
# Run all tests
make test

# Build binaries locally
make build

# Lint
make lint

# Rebuild and restart a single service (e.g. after code change)
docker-compose up --build auth-service
```

---

## Design Decisions

**Why three separate services?** Each domain (auth, rides, notifications) has a distinct failure boundary. A crash in the notification service won't affect ride creation or authentication.

**Why Redis alongside Postgres?** JWT validation happens on every authenticated request. Caching session state in Redis avoids a round-trip to Postgres on every API call, keeping latency low under concurrent load.

**Why Kubernetes manifests?** Docker compose is great for local development, but the `/k8s` manifests show how this would scale in a real environment — with health probes, resource limits, and rolling update strategies.
