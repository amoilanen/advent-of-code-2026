.PHONY: all run test cover lint fmt

all: lint test

run:
	go run ./cmd/aoc2026 $(if $(DAY),-day $(DAY))

test:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint:
	test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	go tool staticcheck ./...

fmt:
	gofmt -w .
