.PHONY: run build tidy lint

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy

lint:
	golangci-lint run ./...
