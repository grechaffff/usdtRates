package calculator

import (
	"fmt"

	"github.com/usdt-rates/internal/exchange"
)

// Calculator defines the interface for computing final rates from spot data.
type Calculator interface {
	// Calculate computes a single price value from a slice of spot entries.
	Calculate(entries []exchange.SpotEntry) (float64, error)
}

// TopN returns the price at position N in the sorted entries array.
type TopN struct {
	N int
}

// NewTopN creates a TopN calculator with the given position index.
func NewTopN(n int) *TopN {
	return &TopN{N: n}
}

// Calculate returns the price at the N-th position in the entries slice.
func (t *TopN) Calculate(entries []exchange.SpotEntry) (float64, error) {
	if len(entries) == 0 {
		return 0, fmt.Errorf("empty entries slice")
	}
	if t.N < 0 || t.N >= len(entries) {
		return 0, fmt.Errorf("index N=%d out of range [0, %d)", t.N, len(entries))
	}
	return entries[t.N].Price, nil
}

// AvgNM computes the average price of entries in the range [N, M].
type AvgNM struct {
	N int
	M int
}

// NewAvgNM creates an AvgNM calculator with the given range boundaries.
func NewAvgNM(n, m int) *AvgNM {
	return &AvgNM{N: n, M: m}
}

// Calculate returns the average price of entries between indices N and M (inclusive).
func (a *AvgNM) Calculate(entries []exchange.SpotEntry) (float64, error) {
	if len(entries) == 0 {
		return 0, fmt.Errorf("empty entries slice")
	}
	if a.N < 0 || a.M < 0 {
		return 0, fmt.Errorf("negative indices: N=%d, M=%d", a.N, a.M)
	}
	if a.N > a.M {
		return 0, fmt.Errorf("N=%d must be <= M=%d", a.N, a.M)
	}
	if a.M >= len(entries) {
		return 0, fmt.Errorf("index M=%d out of range [0, %d)", a.M, len(entries))
	}

	var sum float64
	count := 0
	for i := a.N; i <= a.M; i++ {
		sum += entries[i].Price
		count++
	}

	return sum / float64(count), nil
}

// New creates a Calculator based on the method name and parameters.
func New(method string, n, m int) (Calculator, error) {
	switch method {
	case "topN":
		return NewTopN(n), nil
	case "avgNM":
		return NewAvgNM(n, m), nil
	default:
		return nil, fmt.Errorf("unknown calculation method: %s", method)
	}
}
