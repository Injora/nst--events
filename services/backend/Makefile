# NST-Events Go Backend Makefile (Phase A)
# All targets run from services/backend/ and exit nonzero on failure.

OAPI_CODEGEN_VER := v2.8.1
OPENAPI_TS_VER := 7.13.0
REDOCLY_VER := 2.87.0
GOLANGCI_LINT_VER := v2.16.0

OPENAPI_SPEC := api/openapi/openapi.yaml
OPENAPI_CFG := api/openapi/codegen.yaml
REDOCLY_CFG := api/openapi/redocly.yaml
TS_OUT := ../../packages/shared/src/generated/openapi.ts
SQLC_VER := v1.31.1

.PHONY: build test test-race test-integration lint vet fmt-check generate-api lint-openapi sqlc-generate check

## build: Compile all Go packages and binaries
build:
	go build ./...

## test: Run Go unit tests
test:
	go test -count=1 ./...

## test-race: Run Go unit tests with the race detector
test-race:
	go test -race -count=1 ./...

## test-integration: Run PostgreSQL + PgBouncer integration tests (requires DATABASE_URL, DIRECT_DATABASE_URL, ADMIN_DATABASE_URL)
test-integration:
	go test -tags=integration -race -count=1 -v ./tests/integration/...

## sqlc-generate: Generate type-safe Go database queries from db/schema.sql and db/queries/
sqlc-generate:
	cd db && go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VER) generate
	gofmt -s -w internal/database/sqlc

## vet: Run go vet across all packages
vet:
	go vet ./...

## fmt-check: Verify all Go files are gofmt-clean
fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Unformatted Go files:"; gofmt -l .; exit 1)

## lint: Run golangci-lint (pinned v2.16.0 if invoked via go run)
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VER) run; \
	fi

## lint-openapi: Validate OpenAPI 3.1 contract with @redocly/cli 2.87.0
lint-openapi:
	pnpm --package=@redocly/cli@$(REDOCLY_VER) dlx redocly lint --config $(REDOCLY_CFG) $(OPENAPI_SPEC)

## generate-api: Generate deterministic Go and TypeScript types from OpenAPI 3.1
generate-api:
	mkdir -p internal/http/openapi
	go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VER) -config $(OPENAPI_CFG) $(OPENAPI_SPEC)
	gofmt -s -w internal/http/openapi/openapi.gen.go
	mkdir -p $$(dirname $(TS_OUT))
	pnpm dlx openapi-typescript@$(OPENAPI_TS_VER) $(OPENAPI_SPEC) -o $(TS_OUT)

## check: Run formatting, vet, build, race tests, lint, and OpenAPI validation
check: fmt-check vet build test-race lint lint-openapi
