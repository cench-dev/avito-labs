package grpcserver

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
)

func (s *Service) FinishTrip(ctx context.Context, req *pb.FinishTripRequest) (*pb.Trip, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if _, err := uuid.Parse(req.TripId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip id")
	}

	if err := s.finisher.Finish(ctx, req.TripId, time.Now()); err != nil {
		return nil, mapError(err)
	}

	trip, err := s.getter.Get(ctx, req.TripId)
	if err != nil {
		return nil, mapError(err)
	}

	return toProtoTrip(trip), nil
}
