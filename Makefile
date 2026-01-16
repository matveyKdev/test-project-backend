APP_NAME=miniapp

.PHONY: run build migrate

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

migrate:
	psql "$(DATABASE_URL)" -f migrations/0001_init.sql