package grpcserver

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
	"github.com/cench-dev/avito-labs/internal/model"
)

func (s *Service) AddPosition(ctx context.Context, req *pb.AddPositionRequest) (*pb.AddPositionResponse, error) {
	if req == nil || req.Coordinates == nil {
		return nil, status.Error(codes.InvalidArgument, "coordinates are required")
	}

	tripID, err := uuid.Parse(req.TripId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip id")
	}

	recordedAt, ok := validTimestamp(req.RecordedAt)
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "invalid recorded_at")
	}

	coordinates := req.Coordinates
	if math.IsNaN(coordinates.Latitude) || math.IsInf(coordinates.Latitude, 0) ||
		math.IsNaN(coordinates.Longitude) || math.IsInf(coordinates.Longitude, 0) ||
		coordinates.Latitude < -90 || coordinates.Latitude > 90 ||
		coordinates.Longitude < -180 || coordinates.Longitude > 180 ||
		recordedAt.After(time.Now().Add(time.Minute)) {
		return nil, status.Error(codes.InvalidArgument, "invalid position data")
	}

	position := model.TripPosition{
		TripID:     tripID.String(),
		Latitude:   coordinates.Latitude,
		Longitude:  coordinates.Longitude,
		RecordedAt: recordedAt,
	}

	id, err := s.positions.Create(ctx, position)
	if err != nil {
		return nil, mapError(err)
	}

	s.worker.Cancel(position.TripID)
	position.ID = id

	return &pb.AddPositionResponse{
		Position: toProtoPosition(position),
	}, nil
}
