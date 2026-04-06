package server

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/usdt-rates/api/proto"
	"github.com/usdt-rates/internal/metrics"
	"github.com/usdt-rates/internal/repository"
	"github.com/usdt-rates/internal/service"
)

// RatesServer implements the gRPC RatesService.
type RatesServer struct {
	pb.UnimplementedRatesServiceServer
	svc    service.RatesService
	repo   repository.Repository
	logger *zap.Logger
}

// NewRatesServer creates a new gRPC server for rates.
func NewRatesServer(svc service.RatesService, repo repository.Repository, logger *zap.Logger) *RatesServer {
	return &RatesServer{
		svc:    svc,
		repo:   repo,
		logger: logger,
	}
}

// GetRates handles the GetRates gRPC call.
func (s *RatesServer) GetRates(ctx context.Context, _ *pb.GetRatesRequest) (*pb.GetRatesResponse, error) {
	tracer := otel.Tracer("grpc")
	ctx, span := tracer.Start(ctx, "RatesServer.GetRates")
	defer span.End()

	metrics.GRPCRequestsTotal.WithLabelValues("GetRates").Inc()

	result, err := s.svc.GetRates(ctx)
	if err != nil {
		s.logger.Error("failed to get rates", zap.Error(err))
		metrics.GRPCErrorsTotal.WithLabelValues("GetRates").Inc()
		return nil, status.Errorf(codes.Internal, "failed to get rates: %v", err)
	}

	return &pb.GetRatesResponse{
		Ask:       result.Ask,
		Bid:       result.Bid,
		Timestamp: timestamppb.New(result.Timestamp),
	}, nil
}

// HealthCheck handles the HealthCheck gRPC call.
func (s *RatesServer) HealthCheck(ctx context.Context, _ *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	tracer := otel.Tracer("grpc")
	_, span := tracer.Start(ctx, "RatesServer.HealthCheck")
	defer span.End()

	metrics.GRPCRequestsTotal.WithLabelValues("HealthCheck").Inc()

	if err := s.repo.Ping(ctx); err != nil {
		s.logger.Error("health check failed", zap.Error(err))
		metrics.GRPCErrorsTotal.WithLabelValues("HealthCheck").Inc()
		return &pb.HealthCheckResponse{
			Status: "unhealthy",
		}, nil
	}

	return &pb.HealthCheckResponse{
		Status: "healthy",
	}, nil
}
