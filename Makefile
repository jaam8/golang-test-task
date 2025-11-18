ENV_FILE ?= .env

.EXPORT_ALL_VARIABLES:
include $(ENV_FILE)

PG_DSN = postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable


migration-add:
	@goose -s --dir ./migrations create $(word 2, $(MAKECMDGOALS)) sql

migration-up:
	@goose -dir $(MIGRATIONS_PATH) postgres "$(PG_DSN)" up

swag-gen:
	swag init -g cmd/main.go -o docs

print-dsn:
	@echo "$(PG_DSN)"

test:
	go test ./...

%:
	@:
