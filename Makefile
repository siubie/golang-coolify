.PHONY: gen fmt lint test build run up down migrate-up migrate-down

gen:
	oapi-codegen -config oapi-codegen.yaml api/openapi.yaml

fmt:
	gofmt -w . && goimports -w .

lint:
	golangci-lint run

test:
	go test -race -cover ./...

build:
	CGO_ENABLED=0 go build -o ./tmp/server ./cmd/server

run: up
	go run ./cmd/server

up:
	docker compose up -d postgres redis

down:
	docker compose down

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down 1
