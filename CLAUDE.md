# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Run web server
make run-web

# Run Kafka consumer worker
make run-worker

# Run all integration tests (requires running PostgreSQL)
make test

# Run a single test
go test ./test/ -v -run TestRegisterSuccess

# Lint and format
make lint   # go vet ./...
make fmt    # go fmt ./...

# Build binaries
make build-web
make build-worker

# Database migrations (requires DATABASE_USERNAME + DATABASE_PASSWORD in .env)
make migrate-up
make migrate-down
make migrate-create name=create_table_xxx
```

## Environment Setup

Copy `.env.example` to `.env` and set credentials before running anything:

```bash
cp .env.example .env
docker-compose up -d    # start PostgreSQL + Kafka
make migrate-up
```

`config.json` holds non-sensitive defaults (host, port, pool sizes, feature flags). Sensitive values (`DATABASE_USERNAME`, `DATABASE_PASSWORD`) live in `.env` only. Viper merges both: env vars override `config.json` via `AutomaticEnv()` with a `.` → `_` key replacer, so `DATABASE_USERNAME` maps to `database.username`.

Kafka producer is **disabled by default** (`kafka.producer.enabled: false`) — the app and tests run without Kafka.

## Architecture

This is a layered clean architecture. Dependency direction is strictly inward:

```
delivery (http/messaging) → usecase → repository → entity
                                    ↘ gateway (messaging)
```

### Key Wiring File

[internal/config/app.go](internal/config/app.go) is the single place where all dependencies are constructed and wired together manually (no DI framework). When adding a new entity, this is where you register it.

### Generics-based patterns

Two generic base types reduce boilerplate across entities:

- **`Repository[T]`** ([internal/repository/repository.go](internal/repository/repository.go)) — embed this in entity-specific repositories to get `Create`, `Update`, `Delete`, `FindById`, `CountById`. The `*gorm.DB` is passed as a parameter to every method so the caller controls transactions.

- **`Producer[T Event]`** ([internal/gateway/messaging/producer.go](internal/gateway/messaging/producer.go)) — embed this in entity-specific producers. Nil-safe: silently skips publishing when Kafka is disabled.

### Use case patterns

- Always wrap writes in `tx := u.DB.Begin(); defer tx.Rollback()` — pass `tx` to repository calls, then `tx.Commit()`.
- Validate with `u.Validate.Struct(request)` before any DB work.
- Return `fiber.ErrXxx` errors (e.g. `fiber.ErrBadRequest`, `fiber.ErrConflict`) — the Fiber error handler in [internal/config/fiber.go](internal/config/fiber.go) converts them to `WebResponse` JSON automatically.
- Publish Kafka events after `Commit()`, not before.

### HTTP delivery

- Auth middleware ([internal/delivery/http/middleware/auth_middleware.go](internal/delivery/http/middleware/auth_middleware.go)) verifies the `Authorization` header via `UserUseCase.Verify()` and stores `*model.Auth` in `ctx.Locals("auth")`. Retrieve it with `middleware.GetUser(ctx)`.
- Routes are split into guest (no auth) and auth groups in [internal/delivery/http/route/route.go](internal/delivery/http/route/route.go).
- All responses use `model.WebResponse[T]` for consistency.

### Adding a new entity

1. Migration SQL → `db/migrations/`
2. Entity struct → `internal/entity/`
3. Request/response models + event + converter → `internal/model/` and `internal/model/converter/`
4. Repository (embed `Repository[T]`) → `internal/repository/`
5. Producer (embed `Producer[T]`) → `internal/gateway/messaging/`
6. Use case → `internal/usecase/`
7. Controller → `internal/delivery/http/`
8. Consumer → `internal/delivery/messaging/`
9. Register routes in [internal/delivery/http/route/route.go](internal/delivery/http/route/route.go)
10. Wire in [internal/config/app.go](internal/config/app.go)
11. Integration tests → `test/`

### Tests

Tests in `test/` are integration tests that hit a real PostgreSQL database. `test/init.go` bootstraps the full application (same `Bootstrap()` as production). Each test calls `ClearAll()` from `helper_test.go` to reset state. Use `app.Test(request)` from Fiber to execute HTTP requests without a running server.
