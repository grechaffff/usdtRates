.PHONY: build test docker-build run lint proto clean

APP_NAME := usdt-rates
DOCKER_IMAGE := $(APP_NAME):latest

# Build the application binary.
build: proto
	go build -o ./bin/app ./cmd/app

# Run unit tests.
test:
	go test -v -race -count=1 ./...

# Build Docker image.
docker-build:
	docker build -t $(DOCKER_IMAGE) .

# Run the application locally (requires PostgreSQL).
run: build
	./bin/app

# Run golangci-lint.
lint:
	golangci-lint run ./...

# Generate protobuf Go code from .proto files.
proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/rates.proto

# Start all services with Docker Compose.
up:
	docker-compose up -d

# Stop all services.
down:
	docker-compose down

# Start with tracing enabled (Jaeger).
up-tracing:
	docker-compose --profile tracing up -d

# Remove build artifacts.
clean:
	rm -rf ./bin
	rm -f api/proto/*.pb.go
