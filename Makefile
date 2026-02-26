.PHONY: run test test-e2e deps migrate proto docker-up docker-down

# Download deps and generate go.sum (run once after clone if go.sum is missing)
deps:
	$(GO) mod tidy

# Ensure go is found: add common install paths (macOS Homebrew, standard install)
export PATH := /usr/local/go/bin:/opt/homebrew/bin:$(PATH)
GO ?= go

# Start Spanner emulator
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Run DDL against emulator (requires gcloud and emulator running)
# Example: SPANNER_EMULATOR_HOST=localhost:9010 make migrate
migrate:
	@echo "Apply migrations manually with gcloud spanner or cbt."
	@echo "Example: gcloud spanner databases ddl update test-db --instance=test-instance --project=test-project --ddl-file=migrations/001_initial_schema.sql"
	@echo "With emulator: SPANNER_EMULATOR_HOST=localhost:9010 gcloud ..."

# Run tests
test:
	$(GO) test ./...

# Run E2E tests (requires Spanner emulator and migrated DB)
test-e2e:
	SPANNER_EMULATOR_HOST=localhost:9010 $(GO) test -v ./tests/e2e/...

# Start gRPC server (set SPANNER_EMULATOR_HOST for local)
run:
	$(GO) run ./cmd/server
