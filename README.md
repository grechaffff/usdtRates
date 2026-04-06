# USDT Rates gRPC Service

A gRPC microservice for fetching USDT exchange rates from the [Grinex](https://grinex.io) cryptocurrency exchange. The service retrieves spot order book data, computes final ask/bid prices using configurable methods, stores results in PostgreSQL, and exposes Prometheus metrics and OpenTelemetry tracing.

## Features

- **gRPC API** with `GetRates` and `HealthCheck` methods
- **Grinex exchange integration** via HTTP API (using [resty](https://github.com/go-resty/resty))
- **Configurable rate calculation**: `topN` (N-th position) or `avgNM` (average over range [N, M])
- **PostgreSQL storage** with automatic migrations
- **Prometheus metrics** (request counts, error counts, latency histograms)
- **OpenTelemetry tracing** (optional, with Jaeger support)
- **Structured logging** with [zap](https://github.com/uber-go/zap)
- **Graceful shutdown** on SIGINT/SIGTERM
- **Docker & Docker Compose** setup

## Prerequisites

- Go 1.25+
- Docker & Docker Compose
- `protoc` (Protocol Buffers compiler) — for proto code generation
- `protoc-gen-go` and `protoc-gen-go-grpc` — Go protoc plugins
- `golangci-lint` — for linting

### Installing Go protoc plugins

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Installing golangci-lint

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

## Quick Start

### Using Docker Compose (recommended)

```bash
git clone <repository-url>
cd usdt-rates

# Build and start all services
make docker-build
docker-compose up -d
```

The app will automatically:
1. Wait for PostgreSQL to be healthy
2. Run database migrations
3. Start the gRPC server on port `50051`
4. Start the Prometheus metrics server on port `9090`

### Local Development

```bash
# Generate protobuf code
make proto

# Build the binary
make build

# Start PostgreSQL (via Docker Compose)
docker-compose up -d postgres

# Run the application
make run
```

## Configuration

All parameters can be set via **command-line flags** or **environment variables**. Environment variables take precedence over default values.

| Flag | Environment Variable | Default | Description |
|------|---------------------|---------|-------------|
| `--grpc-port` | `GRPC_PORT` | `50051` | gRPC server port |
| `--metrics-port` | `METRICS_PORT` | `9090` | Prometheus metrics HTTP port |
| `--db-host` | `DB_HOST` | `localhost` | PostgreSQL host |
| `--db-port` | `DB_PORT` | `5432` | PostgreSQL port |
| `--db-user` | `DB_USER` | `postgres` | PostgreSQL user |
| `--db-password` | `DB_PASSWORD` | `postgres` | PostgreSQL password |
| `--db-name` | `DB_NAME` | `usdt_rates` | PostgreSQL database name |
| `--db-sslmode` | `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `--grinex-url` | `GRINEX_BASE_URL` | `https://grinex.io` | Grinex API base URL |
| `--grinex-symbol` | `GRINEX_SYMBOL` | `usdta7a5` | Trading symbol to query |
| `--calc-method` | `CALC_METHOD` | `topN` | Calculation method: `topN` or `avgNM` |
| `--calc-n` | `CALC_N` | `0` | N parameter for topN / avgNM |
| `--calc-m` | `CALC_M` | `5` | M parameter for avgNM |
| `--otel-endpoint` | `OTEL_ENDPOINT` | _(empty)_ | OpenTelemetry collector HTTP endpoint |

### Example: Running with flags

```bash
./bin/app \
  --grpc-port=50051 \
  --db-host=localhost \
  --db-port=5432 \
  --db-user=postgres \
  --db-password=postgres \
  --db-name=usdt_rates \
  --grinex-symbol=usdta7a5 \
  --calc-method=avgNM \
  --calc-n=0 \
  --calc-m=5
```

### Example: Running with environment variables

```bash
export DB_HOST=localhost
export DB_PASSWORD=secret
export GRINEX_SYMBOL=usdta7a5
export CALC_METHOD=avgNM
export CALC_N=0
export CALC_M=10
./bin/app
```

## Grinex API

The service uses the Grinex spot depth API:

```
GET https://grinex.io/api/v1/spot/depth?symbol=usdta7a5
```

Response format:
```json
{
  "timestamp": 1700000000,
  "asks": [
    {"price": "80.86", "volume": "142266.71", "amount": "11503686.28"},
    ...
  ],
  "bids": [
    {"price": "80.76", "volume": "4863.79", "amount": "392800.00"},
    ...
  ]
}
```

## Calculation Methods

The service fetches the order book (arrays of ask and bid entries sorted by price) from Grinex and computes final values:

- **`topN`** — returns the price at index N of the array (0-based). For asks, index 0 is the lowest (best) ask; for bids, index 0 is the highest (best) bid.
- **`avgNM`** — returns the arithmetic mean of prices in the range [N, M] (inclusive, 0-based indices).

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make build` | Build the application binary |
| `make test` | Run unit tests with race detector |
| `make docker-build` | Build the Docker image |
| `make run` | Build and run the application locally |
| `make lint` | Run golangci-lint |
| `make proto` | Generate protobuf Go code |
| `make up` | Start all services via Docker Compose |
| `make down` | Stop all Docker Compose services |
| `make up-tracing` | Start with Jaeger tracing enabled |
| `make clean` | Remove build artifacts |

## gRPC API

### GetRates

Fetches the current USDT rate from Grinex, computes ask/bid values, saves to the database, and returns the result.

```protobuf
rpc GetRates(GetRatesRequest) returns (GetRatesResponse);
```

**Response fields:**
- `ask` (double) — computed ask price
- `bid` (double) — computed bid price
- `timestamp` (google.protobuf.Timestamp) — when the rate was fetched

### HealthCheck

Verifies the service and database connectivity.

```protobuf
rpc HealthCheck(HealthCheckRequest) returns (HealthCheckResponse);
```

**Response fields:**
- `status` (string) — `"healthy"` or `"unhealthy"`

### Testing with grpcurl

```bash
# Health check
grpcurl -plaintext localhost:50051 rates.RatesService/HealthCheck

# Get rates
grpcurl -plaintext localhost:50051 rates.RatesService/GetRates
```

## Monitoring

### Prometheus Metrics

Available at `http://localhost:9090/metrics`:

- `grpc_requests_total{method}` — total gRPC requests by method
- `grpc_errors_total{method}` — total failed gRPC requests by method
- `rate_fetch_duration_seconds` — histogram of rate fetch latencies

### OpenTelemetry Tracing

To enable tracing with Jaeger:

```bash
# Start with Jaeger
make up-tracing

# Set the OTEL endpoint
export OTEL_ENDPOINT=localhost:4318
```

View traces in the Jaeger UI at `http://localhost:16686`.

## Database

The service uses PostgreSQL with automatic schema migrations applied on startup.

### Schema

```sql
CREATE TABLE rates (
    id         BIGSERIAL PRIMARY KEY,
    ask        DOUBLE PRECISION NOT NULL,
    bid        DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_rates_created_at ON rates (created_at DESC);
```

## Project Structure

```
.
├── api/proto/              # Protobuf definitions and generated code
│   ├── rates.proto
│   ├── rates.pb.go         # Generated by protoc
│   └── rates_grpc.pb.go    # Generated by protoc
├── cmd/app/
│   └── main.go             # Application entry point
├── internal/
│   ├── calculator/          # Rate calculation methods (topN, avgNM)
│   ├── config/              # Configuration (flags + env vars)
│   ├── exchange/            # Grinex HTTP API client (resty)
│   ├── metrics/             # Prometheus metrics definitions
│   ├── repository/          # PostgreSQL data access layer
│   ├── server/              # gRPC server implementation
│   ├── service/             # Business logic layer
│   └── tracing/             # OpenTelemetry setup
├── migrations/              # SQL migration files
├── .golangci.yml            # Linter configuration
├── docker-compose.yml       # Docker Compose stack
├── Dockerfile               # Multi-stage build with proto generation
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Running Tests

```bash
make test
```

All key functionality is covered by unit tests using mocks (testify/mock):
- Exchange client (HTTP response parsing)
- Calculator (topN, avgNM edge cases)
- Service layer (business logic orchestration)
- gRPC server (request handling, health checks)
- Configuration (env vars, DSN building)

## License

MIT
