package grpcserver

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
)

func (s *Service) ListPositions(ctx context.Context, req *pb.ListPositionsRequest) (*pb.ListPositionsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	tripID, err := uuid.Parse(req.TripId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip id")
	}

	positions, err := s.positions.Get(ctx, tripID.String())
	if err != nil {
		return nil, mapError(err)
	}

	response := &pb.ListPositionsResponse{
		Positions: make([]*pb.TripPosition, 0, len(positions)),
	}

	for _, position := range positions {
		response.Positions = append(response.Positions, toProtoPosition(position))
	}

	return response, nil
}
