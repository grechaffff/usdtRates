package calculator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/usdt-rates/internal/exchange"
)

var testEntries = []exchange.SpotEntry{
	{Price: 90.0, Volume: 1.0},
	{Price: 91.0, Volume: 2.0},
	{Price: 92.0, Volume: 3.0},
	{Price: 93.0, Volume: 4.0},
	{Price: 94.0, Volume: 5.0},
}

func TestTopN_Calculate(t *testing.T) {
	tests := []struct {
		name    string
		n       int
		want    float64
		wantErr bool
	}{
		{name: "first element", n: 0, want: 90.0},
		{name: "middle element", n: 2, want: 92.0},
		{name: "last element", n: 4, want: 94.0},
		{name: "negative index", n: -1, wantErr: true},
		{name: "out of range", n: 10, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := NewTopN(tt.n)
			got, err := calc.Calculate(testEntries)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTopN_EmptySlice(t *testing.T) {
	calc := NewTopN(0)
	_, err := calc.Calculate([]exchange.SpotEntry{})
	assert.Error(t, err)
}

func TestAvgNM_Calculate(t *testing.T) {
	tests := []struct {
		name    string
		n, m    int
		want    float64
		wantErr bool
	}{
		{name: "full range", n: 0, m: 4, want: 92.0},
		{name: "single element", n: 2, m: 2, want: 92.0},
		{name: "sub range", n: 1, m: 3, want: 92.0},
		{name: "first two", n: 0, m: 1, want: 90.5},
		{name: "n > m", n: 3, m: 1, wantErr: true},
		{name: "m out of range", n: 0, m: 10, wantErr: true},
		{name: "negative n", n: -1, m: 2, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := NewAvgNM(tt.n, tt.m)
			got, err := calc.Calculate(testEntries)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.InDelta(t, tt.want, got, 0.001)
		})
	}
}

func TestAvgNM_EmptySlice(t *testing.T) {
	calc := NewAvgNM(0, 1)
	_, err := calc.Calculate([]exchange.SpotEntry{})
	assert.Error(t, err)
}

func TestNew(t *testing.T) {
	calc, err := New("topN", 0, 0)
	require.NoError(t, err)
	assert.IsType(t, &TopN{}, calc)

	calc, err = New("avgNM", 0, 5)
	require.NoError(t, err)
	assert.IsType(t, &AvgNM{}, calc)

	_, err = New("unknown", 0, 0)
	assert.Error(t, err)
}
