package exchange

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestParseDepthEntries(t *testing.T) {
	tests := []struct {
		name    string
		input   []depthEntry
		want    []SpotEntry
		wantErr bool
	}{
		{
			name: "valid entries",
			input: []depthEntry{
				{Price: "100.50", Volume: "10.0", Amount: "1005.0"},
				{Price: "101.00", Volume: "5.5", Amount: "555.5"},
			},
			want: []SpotEntry{
				{Price: 100.50, Volume: 10.0},
				{Price: 101.00, Volume: 5.5},
			},
		},
		{
			name:  "empty slice",
			input: []depthEntry{},
			want:  []SpotEntry{},
		},
		{
			name:    "invalid price",
			input:   []depthEntry{{Price: "abc", Volume: "10.0", Amount: "100.0"}},
			wantErr: true,
		},
		{
			name:    "invalid volume",
			input:   []depthEntry{{Price: "100.50", Volume: "xyz", Amount: "100.0"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDepthEntries(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseOrderBook(t *testing.T) {
	resp := &orderBookResponse{
		Timestamp: 1700000000,
		Asks: []depthEntry{
			{Price: "90.0", Volume: "1.0", Amount: "90.0"},
			{Price: "91.0", Volume: "2.0", Amount: "182.0"},
		},
		Bids: []depthEntry{
			{Price: "89.0", Volume: "3.0", Amount: "267.0"},
			{Price: "88.0", Volume: "4.0", Amount: "352.0"},
		},
	}

	ob, err := parseOrderBook(resp)
	require.NoError(t, err)
	assert.Len(t, ob.Asks, 2)
	assert.Len(t, ob.Bids, 2)
	assert.Equal(t, 90.0, ob.Asks[0].Price)
	assert.Equal(t, 89.0, ob.Bids[0].Price)
}

func TestGrinexClient_FetchOrderBook(t *testing.T) {
	resp := orderBookResponse{
		Timestamp: 1700000000,
		Asks: []depthEntry{
			{Price: "90.5", Volume: "10.0", Amount: "905.0"},
			{Price: "91.0", Volume: "20.0", Amount: "1820.0"},
		},
		Bids: []depthEntry{
			{Price: "89.5", Volume: "15.0", Amount: "1342.5"},
			{Price: "89.0", Volume: "25.0", Amount: "2225.0"},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/spot/depth", r.URL.Path)
		assert.Equal(t, "usdta7a5", r.URL.Query().Get("symbol"))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewGrinexClient(server.URL, "usdta7a5", logger)

	ob, err := client.FetchOrderBook(context.Background())
	require.NoError(t, err)
	assert.Len(t, ob.Asks, 2)
	assert.Len(t, ob.Bids, 2)
	assert.Equal(t, 90.5, ob.Asks[0].Price)
	assert.Equal(t, 89.5, ob.Bids[0].Price)
}

func TestGrinexClient_FetchOrderBook_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("internal server error"))
	}))
	defer server.Close()

	logger, _ := zap.NewDevelopment()
	client := NewGrinexClient(server.URL, "usdta7a5", logger)

	_, err := client.FetchOrderBook(context.Background())
	assert.Error(t, err)
}
