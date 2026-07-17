.PHONY: build run db-up db-down migrate-up migrate-down seed seed-large fmt-check vet test race check

DATABASE_URL ?= postgres://postgres:postgres@localhost:5433/mailbox_org?sslmode=disable

build:
	go build -trimpath -o bin/server ./cmd/server

run: build
	DATABASE_URL=$(DATABASE_URL) ./bin/server

db-up:
	docker compose up -d db

db-down:
	docker compose down -v

migrate-up:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate -direction up

migrate-down:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate -direction down

seed:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/seed

seed-large:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/seed -large

fmt-check:
	test -z "$$(gofmt -l .)"

vet:
	go vet ./...

test:
	DATABASE_URL=$(DATABASE_URL) go test ./... -count=1

race:
	DATABASE_URL=$(DATABASE_URL) go test -race ./... -count=1

check: db-up migrate-up seed fmt-check vet test race
