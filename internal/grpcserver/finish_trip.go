package grpcserver

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
)

func (s *Service) FinishTrip(ctx context.Context, req *pb.FinishTripRequest) (*pb.FinishTripResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if _, err := uuid.Parse(req.Id); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip id")
	}

	if err := s.finisher.Finish(ctx, req.Id, time.Now()); err != nil {
		return nil, mapError(err)
	}

	trip, err := s.getter.Get(ctx, req.Id)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.FinishTripResponse{
		Trip: toProtoTrip(trip),
	}, nil
}
