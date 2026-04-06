package exchange

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

// SpotEntry represents a single order book entry with price and volume.
type SpotEntry struct {
	Price  float64
	Volume float64
}

// OrderBook holds the ask and bid arrays from the Grinex exchange.
type OrderBook struct {
	Asks []SpotEntry
	Bids []SpotEntry
}

// Client defines the interface for fetching exchange data.
type Client interface {
	// FetchOrderBook retrieves the current order book for the configured market.
	FetchOrderBook(ctx context.Context) (*OrderBook, error)
}

// GrinexClient implements Client for the Grinex exchange spot API.
type GrinexClient struct {
	client  *resty.Client
	baseURL string
	symbol  string
	logger  *zap.Logger
}

// depthEntry represents a single entry in the Grinex spot depth API response.
type depthEntry struct {
	Price  string `json:"price"`
	Volume string `json:"volume"`
	Amount string `json:"amount"`
}

// orderBookResponse matches the Grinex /api/v1/spot/depth JSON response.
type orderBookResponse struct {
	Timestamp int64        `json:"timestamp"`
	Asks      []depthEntry `json:"asks"`
	Bids      []depthEntry `json:"bids"`
}

// NewGrinexClient creates a new Grinex exchange API client.
func NewGrinexClient(baseURL, symbol string, logger *zap.Logger) *GrinexClient {
	return &GrinexClient{
		client:  resty.New(),
		baseURL: baseURL,
		symbol:  symbol,
		logger:  logger,
	}
}

// FetchOrderBook retrieves the order book from the Grinex exchange API.
// Endpoint: GET /api/v1/spot/depth?symbol={symbol}
func (g *GrinexClient) FetchOrderBook(ctx context.Context) (*OrderBook, error) {
	tracer := otel.Tracer("exchange")
	ctx, span := tracer.Start(ctx, "GrinexClient.FetchOrderBook")
	defer span.End()

	span.SetAttributes(
		attribute.String("exchange.symbol", g.symbol),
		attribute.String("exchange.base_url", g.baseURL),
	)

	url := fmt.Sprintf("%s/api/v1/spot/depth", g.baseURL)

	g.logger.Info("fetching order book from Grinex",
		zap.String("url", url),
		zap.String("symbol", g.symbol),
	)

	var result orderBookResponse
	resp, err := g.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetQueryParam("symbol", g.symbol).
		Get(url)

	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to fetch order book: %w", err)
	}

	if resp.IsError() {
		err := fmt.Errorf("grinex API returned status %d: %s", resp.StatusCode(), resp.String())
		span.RecordError(err)
		return nil, err
	}

	ob, err := parseOrderBook(&result)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to parse order book: %w", err)
	}

	g.logger.Info("order book fetched successfully",
		zap.Int("asks_count", len(ob.Asks)),
		zap.Int("bids_count", len(ob.Bids)),
	)

	return ob, nil
}

// parseOrderBook converts the API response into typed SpotEntry slices.
func parseOrderBook(resp *orderBookResponse) (*OrderBook, error) {
	asks, err := parseDepthEntries(resp.Asks)
	if err != nil {
		return nil, fmt.Errorf("failed to parse asks: %w", err)
	}

	bids, err := parseDepthEntries(resp.Bids)
	if err != nil {
		return nil, fmt.Errorf("failed to parse bids: %w", err)
	}

	return &OrderBook{
		Asks: asks,
		Bids: bids,
	}, nil
}

// parseDepthEntries converts a slice of depthEntry structs to SpotEntry values.
func parseDepthEntries(entries []depthEntry) ([]SpotEntry, error) {
	result := make([]SpotEntry, 0, len(entries))
	for _, entry := range entries {
		price, err := strconv.ParseFloat(entry.Price, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid price %q: %w", entry.Price, err)
		}

		volume, err := strconv.ParseFloat(entry.Volume, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid volume %q: %w", entry.Volume, err)
		}

		result = append(result, SpotEntry{Price: price, Volume: volume})
	}
	return result, nil
}
