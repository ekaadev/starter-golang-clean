---
description: Scaffold a new entity with all clean architecture layers
---

# Add Entity: $ARGUMENTS

Generate all files for a new entity following the clean architecture pattern.

## Steps

1. Create migration files in `db/migrations/`
2. Create entity struct in `internal/entity/`
3. Create request/response models in `internal/model/`
4. Create event model in `internal/model/`
5. Create converter in `internal/model/converter/`
6. Create repository in `internal/repository/` (embed `Repository[T]`)
7. Create producer in `internal/gateway/messaging/` (embed `Producer[T]`)
8. Create use case in `internal/usecase/`
9. Create controller in `internal/delivery/http/`
10. Create consumer in `internal/delivery/messaging/`
11. Update `internal/delivery/http/route/route.go` with new routes
12. Update `internal/config/app.go` Bootstrap with new dependencies
13. Add OpenAPI spec entries in `api/openapi.yaml`
14. Create integration tests in `test/`

Follow the User entity implementation as reference for each layer.
