package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/usdt-rates/internal/exchange"
	"github.com/usdt-rates/internal/repository"
)

// mockExchangeClient is a mock for exchange.Client.
type mockExchangeClient struct {
	mock.Mock
}

func (m *mockExchangeClient) FetchOrderBook(ctx context.Context) (*exchange.OrderBook, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*exchange.OrderBook), args.Error(1)
}

// mockCalculator is a mock for calculator.Calculator.
type mockCalculator struct {
	mock.Mock
}

func (m *mockCalculator) Calculate(entries []exchange.SpotEntry) (float64, error) {
	args := m.Called(entries)
	return args.Get(0).(float64), args.Error(1)
}

func TestGetRates_Success(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	ob := &exchange.OrderBook{
		Asks: []exchange.SpotEntry{{Price: 90.5, Volume: 10.0}},
		Bids: []exchange.SpotEntry{{Price: 89.5, Volume: 15.0}},
	}

	exchMock := new(mockExchangeClient)
	exchMock.On("FetchOrderBook", mock.Anything).Return(ob, nil)

	calcMock := new(mockCalculator)
	calcMock.On("Calculate", ob.Asks).Return(90.5, nil)
	calcMock.On("Calculate", ob.Bids).Return(89.5, nil)

	repoMock := new(repository.MockRepository)
	repoMock.On("SaveRate", mock.Anything, 90.5, 89.5).Return(repository.NewMockRate(90.5, 89.5), nil)

	svc := NewRatesService(exchMock, calcMock, repoMock, logger)

	result, err := svc.GetRates(ctx)
	require.NoError(t, err)
	assert.Equal(t, 90.5, result.Ask)
	assert.Equal(t, 89.5, result.Bid)
	assert.False(t, result.Timestamp.IsZero())

	exchMock.AssertExpectations(t)
	calcMock.AssertExpectations(t)
	repoMock.AssertExpectations(t)
}

func TestGetRates_ExchangeError(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	exchMock := new(mockExchangeClient)
	exchMock.On("FetchOrderBook", mock.Anything).Return(nil, fmt.Errorf("connection refused"))

	calcMock := new(mockCalculator)
	repoMock := new(repository.MockRepository)

	svc := NewRatesService(exchMock, calcMock, repoMock, logger)

	_, err := svc.GetRates(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "fetch order book")
}

func TestGetRates_CalculatorError(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	ob := &exchange.OrderBook{
		Asks: []exchange.SpotEntry{},
		Bids: []exchange.SpotEntry{},
	}

	exchMock := new(mockExchangeClient)
	exchMock.On("FetchOrderBook", mock.Anything).Return(ob, nil)

	calcMock := new(mockCalculator)
	calcMock.On("Calculate", ob.Asks).Return(0.0, fmt.Errorf("empty entries"))

	repoMock := new(repository.MockRepository)

	svc := NewRatesService(exchMock, calcMock, repoMock, logger)

	_, err := svc.GetRates(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "calculate ask")
}

func TestGetRates_RepositoryError(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	ob := &exchange.OrderBook{
		Asks: []exchange.SpotEntry{{Price: 90.5, Volume: 10.0}},
		Bids: []exchange.SpotEntry{{Price: 89.5, Volume: 15.0}},
	}

	exchMock := new(mockExchangeClient)
	exchMock.On("FetchOrderBook", mock.Anything).Return(ob, nil)

	calcMock := new(mockCalculator)
	calcMock.On("Calculate", ob.Asks).Return(90.5, nil)
	calcMock.On("Calculate", ob.Bids).Return(89.5, nil)

	repoMock := new(repository.MockRepository)
	repoMock.On("SaveRate", mock.Anything, 90.5, 89.5).Return(nil, fmt.Errorf("database error"))

	svc := NewRatesService(exchMock, calcMock, repoMock, logger)

	_, err := svc.GetRates(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "save rate")
}
