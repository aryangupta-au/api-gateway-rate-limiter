.PHONY: build run test vet fmt node-test docker-up docker-down

build:
	go build -o bin/gateway ./cmd/gateway

run:
	go run ./cmd/gateway

test:
	go test ./... -race -count=1

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

node-test:
	cd tests-node && node --test

docker-up:
	docker compose up --build

docker-down:
	docker compose down
