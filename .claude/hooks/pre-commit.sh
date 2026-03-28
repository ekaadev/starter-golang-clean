#!/bin/bash
# Pre-commit hook: run Go checks before committing

set -e

echo "Running go fmt..."
go fmt ./...

echo "Running go vet..."
go vet ./...

echo "Running go build..."
go build ./...

echo "All checks passed!"
