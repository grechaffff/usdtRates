package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

// Rate represents a single stored exchange rate record.
type Rate struct {
	ID        int64
	Ask       float64
	Bid       float64
	CreatedAt time.Time
}

// Repository defines the interface for rate storage operations.
type Repository interface {
	// SaveRate persists a rate record and returns the created entry.
	SaveRate(ctx context.Context, ask, bid float64) (*Rate, error)
	// Ping checks the database connection health.
	Ping(ctx context.Context) error
	// Close releases the database connection pool.
	Close()
}

// PostgresRepository implements Repository using PostgreSQL.
type PostgresRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

// NewPostgresRepository creates a new PostgreSQL repository instance.
func NewPostgresRepository(ctx context.Context, dsn string, logger *zap.Logger) (*PostgresRepository, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("connected to PostgreSQL")

	return &PostgresRepository{
		pool:   pool,
		logger: logger,
	}, nil
}

// SaveRate inserts a new rate record into the database.
func (r *PostgresRepository) SaveRate(ctx context.Context, ask, bid float64) (*Rate, error) {
	tracer := otel.Tracer("repository")
	ctx, span := tracer.Start(ctx, "PostgresRepository.SaveRate")
	defer span.End()

	span.SetAttributes(
		attribute.Float64("rate.ask", ask),
		attribute.Float64("rate.bid", bid),
	)

	rate := &Rate{}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO rates (ask, bid, created_at) VALUES ($1, $2, NOW()) RETURNING id, ask, bid, created_at`,
		ask, bid,
	).Scan(&rate.ID, &rate.Ask, &rate.Bid, &rate.CreatedAt)

	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to save rate: %w", err)
	}

	r.logger.Info("rate saved to database",
		zap.Float64("ask", ask),
		zap.Float64("bid", bid),
		zap.Int64("id", rate.ID),
	)

	return rate, nil
}

// Ping checks the database connection.
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

// Close releases the connection pool.
func (r *PostgresRepository) Close() {
	r.pool.Close()
}
