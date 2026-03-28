# Golang Clean Architecture

A Go starter template following clean architecture (layer-based). Includes a User/Auth resource demonstrating the full pattern: CRUD endpoints, token-based auth middleware, Kafka event publishing, and integration tests.

> Based on [khannedy/golang-clean-architecture](https://github.com/khannedy/golang-clean-architecture) with simplifications and PostgreSQL.

## Tech Stack

- **Go** - Language
- **Fiber** - Web framework
- **GORM** - ORM (PostgreSQL)
- **Viper** - Configuration
- **Logrus** - Structured logging
- **Sarama** - Kafka client
- **Validator** - Request validation
- **Testify** - Testing
- **golang-migrate** - Database migrations

## Architecture

```
cmd/
  web/          → HTTP server entrypoint
  worker/       → Kafka consumer entrypoint
internal/
  config/       → Configuration, DI bootstrap
  entity/       → Domain entities (GORM models)
  model/        → DTOs (request/response, events, converters)
  repository/   → Data access layer (generic Repository[T])
  usecase/      → Business logic layer
  delivery/
    http/       → HTTP controllers, middleware, routes
    messaging/  → Kafka consumers
  gateway/
    messaging/  → Kafka producers (generic Producer[T])
db/migrations/  → SQL migration files
api/            → OpenAPI specification
test/           → Integration tests
```

## Getting Started

### Prerequisites

- Go 1.25+
- Docker & Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate)

### Setup

> Expose PostgreSQL port to the host
> If you running posgres in host / computer, you can change the port to 5433 or other port to avoid conflict with host postgres
> Don't forget update in files `docker-compose.yml`, `config.json`, `Makefile`

```bash
# Start PostgreSQL & Kafka
docker-compose up -d

# Run database migrations
make migrate-up

# Start web server
make run-web
```

### API Endpoints

**Guest (no auth):**

```
POST   /api/users          Register (name, email, password)
POST   /api/users/_login   Login (email, password) → returns token
```

**Authenticated (Authorization header):**

```
DELETE /api/users           Logout
GET    /api/users/_current  Get current user
PATCH  /api/users/_current  Update current user
```

### Example Usage

```bash
# Register
curl -X POST http://localhost:3000/api/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"John","email":"john@example.com","password":"secret123"}'

# Login
curl -X POST http://localhost:3000/api/users/_login \
  -H 'Content-Type: application/json' \
  -d '{"email":"john@example.com","password":"secret123"}'

# Get current user (use token from login response)
curl http://localhost:3000/api/users/_current \
  -H 'Authorization: <token>'
```

## Available Commands

```bash
make run-web          # Start web server
make run-worker       # Start Kafka consumer worker
make build-web        # Build web binary
make build-worker     # Build worker binary
make test             # Run integration tests
make lint             # Run go vet
make fmt              # Run go fmt
make migrate-up       # Run migrations
make migrate-down     # Rollback migrations
make migrate-create name=xxx  # Create new migration
```

## Adding a New Entity

Use the Claude Code command `/add-entity <EntityName>` or follow this pattern:

1. Create migration SQL in `db/migrations/`
2. Create entity in `internal/entity/`
3. Create models (request/response, event, converter) in `internal/model/`
4. Create repository in `internal/repository/` (embed `Repository[T]`)
5. Create producer in `internal/gateway/messaging/` (embed `Producer[T]`)
6. Create use case in `internal/usecase/`
7. Create controller in `internal/delivery/http/`
8. Create consumer in `internal/delivery/messaging/`
9. Register routes in `internal/delivery/http/route/route.go`
10. Wire dependencies in `internal/config/app.go`
11. Write tests in `test/`

## Configuration

Configuration is managed via `config.json`. Kafka producer is disabled by default — the app runs without Kafka.

## Reference

- [khannedy/golang-clean-architecture](https://github.com/khannedy/golang-clean-architecture)
