## Stage 1: Generate protobuf code
FROM golang:1.25-alpine AS proto-builder

RUN apk add --no-cache protobuf-dev make git

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

WORKDIR /src
COPY api/proto/rates.proto api/proto/rates.proto

RUN protoc \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    api/proto/rates.proto

## Stage 2: Build the application
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache make git

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Copy generated proto files from previous stage.
COPY --from=proto-builder /src/api/proto/*.go api/proto/

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/app

## Stage 3: Final minimal image
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/app /app

EXPOSE 50051 9090

ENTRYPOINT ["/app"]
