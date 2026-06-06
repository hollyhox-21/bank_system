SWAG ?= go run github.com/swaggo/swag/cmd/swag@v1.16.4
GOOSE ?= go run github.com/pressly/goose/v3/cmd/goose@v3.24.3
MOCKERY ?= go run github.com/vektra/mockery/v3@v3.7.0
GOOSE_DRIVER ?= postgres
GOOSE_DBSTRING ?= postgres://bank:bank@localhost:5432/bank?sslmode=disable
MIGRATIONS_DIR ?= ./migrations
TEST_PACKAGES ?= $(shell go list ./internal/... | grep -v -E "generated|mocks")

.PHONY: docs mocks go-test test migrate-up migrate-down migrate-create

docs:
	$(SWAG) init -g cmd/main.go -o api/docs --parseInternal

# Generate testify mocks from .mockery.yml (mockery v3).
mocks:
	$(MOCKERY)

# Run the full Go test suite.
go-test:
	@go test -v -cover -count=1 -coverprofile=coverage.out $(TEST_PACKAGES)
	@go tool cover -func=coverage.out | awk 'END {gsub(/%/, "", $$3); print "Total coverage: " $$3 "%"}'

go-cover:
	go tool cover -html=coverage.out


migrate-up:
	$(GOOSE) -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up

migrate-down:
	$(GOOSE) -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" down

migrate-create:
	@if [ -z "$(name)" ]; then echo "usage: make migrate-create name=add_table"; exit 1; fi
	$(GOOSE) -dir $(MIGRATIONS_DIR) create $(name) sql
