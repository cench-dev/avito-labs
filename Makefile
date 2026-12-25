.PHONY: migrate run test lint generate

migrate:
	@set -a; . ./.env; set +a; go tool goose -dir migrations postgres "$$DATABASE_URL" up

run:
	@set -a; . ./.env; set +a; go run ./cmd/trip-service

test:
	@go test -race -cover ./...

test-integration:
	@set -a; . ./.env; set +a; go test -race -tags=integration ./internal/txmanager/...

lint:
	@golangci-lint run ./...

generate:
	@buf generate
	@go tool oapi-codegen \
		-generate types,chi-server \
		-package api \
		-o internal/generated/api.gen.go \
		contracts/openapi/trip-service.openapi.yaml
