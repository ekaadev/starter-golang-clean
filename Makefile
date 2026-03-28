.PHONY: run-web run-worker build-web build-worker test lint fmt migrate-up migrate-down migrate-create

# Load .env if it exists
-include .env
export

DATABASE_HOST     ?= localhost
DATABASE_PORT     ?= 5432
DATABASE_NAME     ?= golang_clean
DATABASE_SSLMODE  ?= disable
DATABASE_URL      ?= postgres://$(DATABASE_USERNAME):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=$(DATABASE_SSLMODE)

run-web:
	go run cmd/web/main.go

run-worker:
	go run cmd/worker/main.go

build-web:
	go build -o bin/web cmd/web/main.go

build-worker:
	go build -o bin/worker cmd/worker/main.go

test:
	go test ./test/ -v -count=1

lint:
	go vet ./...

fmt:
	go fmt ./...

migrate-up:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down

migrate-create:
	migrate create -ext sql -dir db/migrations $(name)
