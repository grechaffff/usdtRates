package service

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.uber.org/zap"

	"github.com/usdt-rates/internal/calculator"
	"github.com/usdt-rates/internal/exchange"
	"github.com/usdt-rates/internal/metrics"
	"github.com/usdt-rates/internal/repository"
)

// RateResult holds the computed rate values and timestamp.
type RateResult struct {
	Ask       float64
	Bid       float64
	Timestamp time.Time
}

// RatesService defines the interface for rate operations.
type RatesService interface {
	// GetRates fetches current rates, computes final values, and stores them.
	GetRates(ctx context.Context) (*RateResult, error)
}

// ratesService implements RatesService with exchange, calculator, and repository.
type ratesService struct {
	exchange   exchange.Client
	calculator calculator.Calculator
	repo       repository.Repository
	logger     *zap.Logger
}

// NewRatesService creates a new RatesService instance.
func NewRatesService(
	exc exchange.Client,
	calc calculator.Calculator,
	repo repository.Repository,
	logger *zap.Logger,
) RatesService {
	return &ratesService{
		exchange:   exc,
		calculator: calc,
		repo:       repo,
		logger:     logger,
	}
}

// GetRates fetches the order book, computes final ask/bid values, and saves them.
func (s *ratesService) GetRates(ctx context.Context) (*RateResult, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "RatesService.GetRates")
	defer span.End()

	// Track rate fetch duration for Prometheus.
	start := time.Now()
	defer func() {
		metrics.RateFetchDuration.Observe(time.Since(start).Seconds())
	}()

	// Fetch order book from Grinex exchange.
	ob, err := s.exchange.FetchOrderBook(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order book: %w", err)
	}

	// Calculate final ask value from spot data.
	ask, err := s.calculator.Calculate(ob.Asks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate ask: %w", err)
	}

	// Calculate final bid value from spot data.
	bid, err := s.calculator.Calculate(ob.Bids)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate bid: %w", err)
	}

	// Save rate to the database.
	rate, err := s.repo.SaveRate(ctx, ask, bid)
	if err != nil {
		return nil, fmt.Errorf("failed to save rate: %w", err)
	}

	s.logger.Info("rates computed and saved",
		zap.Float64("ask", ask),
		zap.Float64("bid", bid),
		zap.Time("timestamp", rate.CreatedAt),
	)

	return &RateResult{
		Ask:       rate.Ask,
		Bid:       rate.Bid,
		Timestamp: rate.CreatedAt,
	}, nil
}
