.PHONY: build run migrate-up migrate-down seed seed-large test

DATABASE_URL ?= postgres://postgres:postgres@localhost:5433/mailbox_org?sslmode=disable

build:
	go build -o bin/server ./cmd/server

run: build
	DATABASE_URL=$(DATABASE_URL) ./bin/server

migrate-up:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate -direction up

migrate-down:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate -direction down

seed:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/seed

seed-large:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/seed -large

test:
	go test ./... -v
