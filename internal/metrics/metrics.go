package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// GRPCRequestsTotal counts total gRPC requests by method.
	GRPCRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests.",
		},
		[]string{"method"},
	)

	// GRPCErrorsTotal counts failed gRPC requests by method.
	GRPCErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_errors_total",
			Help: "Total number of failed gRPC requests.",
		},
		[]string{"method"},
	)

	// RateFetchDuration tracks the duration of rate fetch operations.
	RateFetchDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "rate_fetch_duration_seconds",
			Help:    "Duration of rate fetch operations in seconds.",
			Buckets: prometheus.DefBuckets,
		},
	)
)
