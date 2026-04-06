package server

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/usdt-rates/internal/repository"
	"github.com/usdt-rates/internal/service"
)

// mockRatesService implements service.RatesService for testing.
type mockRatesService struct {
	mock.Mock
}

func (m *mockRatesService) GetRates(ctx context.Context) (*service.RateResult, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.RateResult), args.Error(1)
}

func TestRatesServer_GetRates_Success(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	now := time.Now()
	svcMock := new(mockRatesService)
	svcMock.On("GetRates", mock.Anything).Return(&service.RateResult{
		Ask:       90.5,
		Bid:       89.5,
		Timestamp: now,
	}, nil)

	repoMock := new(repository.MockRepository)

	srv := NewRatesServer(svcMock, repoMock, logger)

	resp, err := srv.GetRates(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 90.5, resp.GetAsk())
	assert.Equal(t, 89.5, resp.GetBid())
	assert.NotNil(t, resp.GetTimestamp())

	svcMock.AssertExpectations(t)
}

func TestRatesServer_GetRates_Error(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	svcMock := new(mockRatesService)
	svcMock.On("GetRates", mock.Anything).Return(nil, fmt.Errorf("exchange unavailable"))

	repoMock := new(repository.MockRepository)

	srv := NewRatesServer(svcMock, repoMock, logger)

	_, err := srv.GetRates(ctx, nil)
	assert.Error(t, err)

	svcMock.AssertExpectations(t)
}

func TestRatesServer_HealthCheck_Healthy(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	svcMock := new(mockRatesService)
	repoMock := new(repository.MockRepository)
	repoMock.On("Ping", mock.Anything).Return(nil)

	srv := NewRatesServer(svcMock, repoMock, logger)

	resp, err := srv.HealthCheck(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, "healthy", resp.GetStatus())

	repoMock.AssertExpectations(t)
}

func TestRatesServer_HealthCheck_Unhealthy(t *testing.T) {
	ctx := context.Background()
	logger, _ := zap.NewDevelopment()

	svcMock := new(mockRatesService)
	repoMock := new(repository.MockRepository)
	repoMock.On("Ping", mock.Anything).Return(fmt.Errorf("connection refused"))

	srv := NewRatesServer(svcMock, repoMock, logger)

	resp, err := srv.HealthCheck(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, "unhealthy", resp.GetStatus())

	repoMock.AssertExpectations(t)
}
