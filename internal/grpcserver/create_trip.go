package grpcserver

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripDomain "github.com/cench-dev/avito-labs/internal/domain/trip"
	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
	"github.com/cench-dev/avito-labs/internal/model"
)

func (s *Service) CreateTrip(ctx context.Context, req *pb.CreateTripRequest) (*pb.CreateTripResponse, error) {
	if req == nil || req.StartPoint == nil || req.EndPoint == nil {
		return nil, status.Error(codes.InvalidArgument, "start_point and end_point are required")
	}

	if _, err := uuid.Parse(req.UserId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}

	if _, err := uuid.Parse(req.DriverId); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid driver_id")
	}

	start := req.StartPoint
	end := req.EndPoint

	if req.Price < 0 ||
		math.IsNaN(start.Latitude) || math.IsInf(start.Latitude, 0) ||
		math.IsNaN(start.Longitude) || math.IsInf(start.Longitude, 0) ||
		math.IsNaN(end.Latitude) || math.IsInf(end.Latitude, 0) ||
		math.IsNaN(end.Longitude) || math.IsInf(end.Longitude, 0) ||
		start.Latitude < -90 || start.Latitude > 90 ||
		start.Longitude < -180 || start.Longitude > 180 ||
		end.Latitude < -90 || end.Latitude > 90 ||
		end.Longitude < -180 || end.Longitude > 180 {
		return nil, status.Error(codes.InvalidArgument, "invalid trip data")
	}

	trip := model.Trip{
		ID:             uuid.NewString(),
		UserID:         req.UserId,
		DriverID:       req.DriverId,
		StartLatitude:  start.Latitude,
		StartLongitude: start.Longitude,
		EndLatitude:    end.Latitude,
		EndLongitude:   end.Longitude,
		Price:          req.Price,
		Status:         string(tripDomain.StatusActive),
		StartedAt:      time.Now(),
	}

	if err := s.creator.Create(ctx, trip); err != nil {
		return nil, mapError(err)
	}

	return &pb.CreateTripResponse{Trip: toProtoTrip(trip)}, nil
}
