package repository

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockRepository is a mock implementation of Repository for testing.
type MockRepository struct {
	mock.Mock
}

// SaveRate mocks the SaveRate method.
func (m *MockRepository) SaveRate(ctx context.Context, ask, bid float64) (*Rate, error) {
	args := m.Called(ctx, ask, bid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Rate), args.Error(1)
}

// Ping mocks the Ping method.
func (m *MockRepository) Ping(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// Close mocks the Close method.
func (m *MockRepository) Close() {
	m.Called()
}

// NewMockRate creates a Rate for testing purposes.
func NewMockRate(ask, bid float64) *Rate {
	return &Rate{
		ID:        1,
		Ask:       ask,
		Bid:       bid,
		CreatedAt: time.Now(),
	}
}
