.PHONY: run generate test db-up migrate

run:
	go run ./cmd/api

generate:
	go generate ./...

test:
	go test ./...

db-up:
	docker compose up -d --wait postgres

migrate:
	go run ./cmd/migrate up
