.PHONY: run build test lint clean docker-build docker-up docker-down

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t go-http:latest .

docker-up:
	docker compose up --build

docker-down:
	docker compose down
