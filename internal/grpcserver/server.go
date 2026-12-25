package grpcserver

import (
	"fmt"
	"log/slog"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
	"github.com/cench-dev/avito-labs/internal/observability"
)

func NewServer(addr string, service *Service, logger *slog.Logger, metrics *observability.GRPCMetrics) (*grpc.Server, net.Listener, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, fmt.Errorf("listen gRPC on %s: %w", addr, err)
	}

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(UnaryInterceptors(logger, metrics)),
	)

	pb.RegisterTripServiceServer(server, service)

	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, healthServer)

	reflection.Register(server)

	return server, listener, nil
}
