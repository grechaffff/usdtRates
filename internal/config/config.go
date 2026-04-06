package config

import (
	"flag"
	"os"
	"strconv"
)

// Config holds all application configuration parameters.
type Config struct {
	// gRPC server port.
	GRPCPort string
	// HTTP metrics server port.
	MetricsPort string

	// PostgreSQL connection parameters.
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Grinex API base URL.
	GrinexBaseURL string
	// Trading symbol to query (e.g. "usdta7a5").
	GrinexSymbol string

	// Calculator method: "topN" or "avgNM".
	CalcMethod string
	// N parameter for topN / avgNM.
	CalcN int
	// M parameter for avgNM.
	CalcM int

	// OpenTelemetry collector endpoint.
	OTELEndpoint string
}

// Load reads configuration from flags and environment variables.
// Environment variables take precedence over default flag values.
func Load() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.GRPCPort, "grpc-port", envOrDefault("GRPC_PORT", "50051"), "gRPC server port")
	flag.StringVar(&cfg.MetricsPort, "metrics-port", envOrDefault("METRICS_PORT", "9090"), "Prometheus metrics HTTP port")

	flag.StringVar(&cfg.DBHost, "db-host", envOrDefault("DB_HOST", "localhost"), "PostgreSQL host")
	flag.StringVar(&cfg.DBPort, "db-port", envOrDefault("DB_PORT", "5432"), "PostgreSQL port")
	flag.StringVar(&cfg.DBUser, "db-user", envOrDefault("DB_USER", "postgres"), "PostgreSQL user")
	flag.StringVar(&cfg.DBPassword, "db-password", envOrDefault("DB_PASSWORD", "postgres"), "PostgreSQL password")
	flag.StringVar(&cfg.DBName, "db-name", envOrDefault("DB_NAME", "usdt_rates"), "PostgreSQL database name")
	flag.StringVar(&cfg.DBSSLMode, "db-sslmode", envOrDefault("DB_SSLMODE", "disable"), "PostgreSQL SSL mode")

	flag.StringVar(&cfg.GrinexBaseURL, "grinex-url", envOrDefault("GRINEX_BASE_URL", "https://grinex.io"), "Grinex API base URL")
	flag.StringVar(&cfg.GrinexSymbol, "grinex-symbol", envOrDefault("GRINEX_SYMBOL", "usdta7a5"), "Grinex trading symbol")

	flag.StringVar(&cfg.CalcMethod, "calc-method", envOrDefault("CALC_METHOD", "topN"), "Calculation method: topN or avgNM")
	flag.IntVar(&cfg.CalcN, "calc-n", envOrDefaultInt("CALC_N", 0), "N parameter for calculator")
	flag.IntVar(&cfg.CalcM, "calc-m", envOrDefaultInt("CALC_M", 5), "M parameter for avgNM calculator")

	flag.StringVar(&cfg.OTELEndpoint, "otel-endpoint", envOrDefault("OTEL_ENDPOINT", ""), "OpenTelemetry collector HTTP endpoint")

	flag.Parse()

	return cfg
}

// DSN returns the PostgreSQL connection string.
func (c *Config) DSN() string {
	return "postgres://" + c.DBUser + ":" + c.DBPassword +
		"@" + c.DBHost + ":" + c.DBPort +
		"/" + c.DBName + "?sslmode=" + c.DBSSLMode
}

func envOrDefault(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

func envOrDefaultInt(key string, defaultVal int) int {
	if val, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}
