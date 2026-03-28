---
description: Go clean architecture knowledge - layer responsibilities, dependency rules, and conventions
---

# Go Clean Architecture Guide

## Layer Overview

```
Entity (core)
  ↑
Model (DTOs, events, converters)
  ↑
Repository (data access via GORM)
  ↑
UseCase (business logic, validation, transactions)
  ↑
Delivery (HTTP controllers, Kafka consumers)
```

## Entity Layer (`internal/entity/`)
- Pure Go structs with GORM tags
- No business logic, no imports from other layers
- Must implement `TableName() string`

## Model Layer (`internal/model/`)
- Request/Response DTOs with JSON + validator tags
- Event structs implementing `Event` interface
- `WebResponse[T]` generic wrapper for all API responses
- Converters in `converter/` subpackage

## Repository Layer (`internal/repository/`)
- Generic `Repository[T]` provides CRUD base
- Entity-specific repositories embed the generic base
- Accept `*gorm.DB` as parameter (supports transactions)
- Never start transactions — that's the use case's job

## UseCase Layer (`internal/usecase/`)
- Start transactions with `tx := u.DB.Begin(); defer tx.Rollback()`
- Validate requests with `u.Validate.Struct(request)`
- Call repository methods with tx for writes, u.DB for reads
- Publish events via gateway producer after commit
- Return `fiber.ErrXxx` for HTTP error responses

## Delivery Layer (`internal/delivery/`)
- HTTP controllers parse requests and call use cases
- Kafka consumers deserialize events and process them
- Routes organized in `route/` with guest and auth groups
- Auth middleware extracts token and stores `Auth` in context

## Gateway Layer (`internal/gateway/`)
- Generic `Producer[T]` publishes events to Kafka
- Nil-safe: works even when Kafka is disabled

## Config Layer (`internal/config/`)
- Each infrastructure concern has its own file
- `app.go` Bootstrap function wires all dependencies manually
- No DI framework — explicit constructor injection
