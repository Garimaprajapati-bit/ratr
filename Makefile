.PHONY: run build test lint tidy

run:
	@set -a; . ./.env; set +a; go run cmd/ratr/main.go

build:
	go build -o bin/ratr cmd/ratr/main.go

test:
	go test ./... -v

tidy:
	go mod tidy

lint:
	goimports -w .
	go vet ./...
