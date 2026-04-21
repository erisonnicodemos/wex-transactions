.PHONY: run test build swagger docker-build docker-run tidy lint

## setup: one-command setup — install deps, test, build, and run
setup:
	./setup.sh

## run: start the application locally
run:
	go run ./cmd/api

## test: run all tests
test:
	go test ./... -v -race

## build: compile the binary
build:
	CGO_ENABLED=1 go build -o bin/wex-transactions ./cmd/api

## swagger: regenerate Swagger docs (requires swag: go install github.com/swaggo/swag/cmd/swag@latest)
swagger:
	swag init -g cmd/api/main.go --output docs

## docker-build: build Docker image
docker-build:
	docker build -t wex-transactions .

## docker-run: run Docker container
docker-run:
	docker run -p 8080:8080 wex-transactions

## tidy: tidy and verify go modules
tidy:
	go mod tidy
	go mod verify

## lint: run go vet
lint:
	go vet ./...

## help: list available targets
help:
	@grep -E '^##' Makefile | sed 's/## //'
