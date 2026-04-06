package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "github.com/usdt-rates/api/proto"
	"github.com/usdt-rates/internal/calculator"
	"github.com/usdt-rates/internal/config"
	"github.com/usdt-rates/internal/exchange"
	"github.com/usdt-rates/internal/repository"
	"github.com/usdt-rates/internal/server"
	"github.com/usdt-rates/internal/service"
	"github.com/usdt-rates/internal/tracing"
	"github.com/usdt-rates/migrations"
)

func main() {
	// Initialize structured logger.
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Load configuration from flags and environment variables.
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize OpenTelemetry tracing.
	shutdownTracer, err := tracing.InitTracer(ctx, "usdt-rates", cfg.OTELEndpoint)
	if err != nil {
		logger.Fatal("failed to initialize tracer", zap.Error(err))
	}
	defer shutdownTracer(ctx)

	// Run database migrations.
	if err := runMigrations(cfg.DSN()); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}
	logger.Info("database migrations applied successfully")

	// Initialize repository.
	repo, err := repository.NewPostgresRepository(ctx, cfg.DSN(), logger)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer repo.Close()

	// Initialize exchange client.
	exchClient := exchange.NewGrinexClient(cfg.GrinexBaseURL, cfg.GrinexSymbol, logger)

	// Initialize calculator.
	calc, err := calculator.New(cfg.CalcMethod, cfg.CalcN, cfg.CalcM)
	if err != nil {
		logger.Fatal("failed to create calculator", zap.Error(err))
	}

	// Initialize service layer.
	rateSvc := service.NewRatesService(exchClient, calc, repo, logger)

	svc := server.NewRatesServer(rateSvc, repo, logger)

	// Start Prometheus metrics HTTP server.
	metricsServer := &http.Server{
		Addr:    ":" + cfg.MetricsPort,
		Handler: promhttp.Handler(),
	}
	go func() {
		logger.Info("starting metrics server", zap.String("port", cfg.MetricsPort))
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("metrics server error", zap.Error(err))
		}
	}()

	// Start gRPC server.
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Fatal("failed to listen", zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	pb.RegisterRatesServiceServer(grpcServer, svc)
	reflection.Register(grpcServer)

	go func() {
		logger.Info("starting gRPC server", zap.String("port", cfg.GRPCPort))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("gRPC server error", zap.Error(err))
		}
	}()

	// Graceful shutdown on SIGINT/SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigCh
	logger.Info("received shutdown signal", zap.String("signal", sig.String()))

	// Stop gRPC server gracefully.
	grpcServer.GracefulStop()
	logger.Info("gRPC server stopped")

	// Stop metrics server.
	if err := metricsServer.Close(); err != nil {
		logger.Error("failed to close metrics server", zap.Error(err))
	}
	logger.Info("metrics server stopped")

	logger.Info("application shutdown complete")
}

// runMigrations applies database schema migrations.
func runMigrations(dsn string) error {
	d, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("failed to create migration source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", d, dsn)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	return nil
}
