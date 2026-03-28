---
description: Project conventions and rules for golang-clean architecture
globs: ["**/*.go"]
---

# Project Rules

## Architecture
- Follow clean architecture layers: entity → model → repository → usecase → delivery
- Dependencies flow inward only (delivery depends on usecase, usecase depends on repository, etc.)
- Never import delivery layer from usecase or repository layers

## Naming Conventions
- Entity files: `internal/entity/<name>.go`
- Model files: `internal/model/<name>_model.go`, `<name>_event.go`
- Repository files: `internal/repository/<name>_repository.go`
- UseCase files: `internal/usecase/<name>_usecase.go`
- Controller files: `internal/delivery/http/<name>_controller.go`
- Consumer files: `internal/delivery/messaging/<name>_consumer.go`
- Producer files: `internal/gateway/messaging/<name>_producer.go`
- Converter files: `internal/model/converter/<name>_converter.go`

## Code Style
- Use Go standard formatting (`go fmt`)
- All exported functions must have clear names following Go conventions
- Use dependency injection via constructor functions (New*)
- Use GORM for database operations
- Use Fiber for HTTP handling
- Use struct validation tags with go-playground/validator

## Database
- Use golang-migrate for schema changes: `migrate create -ext sql -dir db/migrations <name>`
- Never use GORM AutoMigrate in production code
- Use transactions for write operations in use cases

## Testing
- Integration tests go in `test/` directory
- Always clean database state before each test
- Use `app.Test()` for HTTP endpoint testing

## Commit Messages
- Use conventional commits: `feat:`, `fix:`, `refactor:`, `test:`, `docs:`
