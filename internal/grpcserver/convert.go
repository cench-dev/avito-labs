package grpcserver

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	tripDomain "github.com/cench-dev/avito-labs/internal/domain/trip"
	pb "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
	"github.com/cench-dev/avito-labs/internal/model"
)

func toProtoTrip(trip model.Trip) *pb.Trip {
	result := &pb.Trip{
		Id:       trip.ID,
		UserId:   trip.UserID,
		DriverId: trip.DriverID,
		StartPoint: &pb.Coordinates{
			Latitude:  trip.StartLatitude,
			Longitude: trip.StartLongitude,
		},
		EndPoint: &pb.Coordinates{
			Latitude:  trip.EndLatitude,
			Longitude: trip.EndLongitude,
		},
		Price:     trip.Price,
		StartedAt: timestamppb.New(trip.StartedAt),
	}

	switch trip.Status {
	case string(tripDomain.StatusActive):
		result.Status = pb.TripStatus_TRIP_STATUS_ACTIVE
	case string(tripDomain.StatusCompleted):
		result.Status = pb.TripStatus_TRIP_STATUS_COMPLETED
	default:
		result.Status = pb.TripStatus_TRIP_STATUS_UNSPECIFIED
	}

	if trip.FinishedAt != nil {
		result.FinishedAt = timestamppb.New(*trip.FinishedAt)
	}

	return result
}

func toProtoPosition(position model.TripPosition) *pb.Position {
	return &pb.Position{
		Id:     position.ID,
		TripId: position.TripID,
		Coordinates: &pb.Coordinates{
			Latitude:  position.Latitude,
			Longitude: position.Longitude,
		},
		RecordedAt: timestamppb.New(position.RecordedAt),
	}
}

func validTimestamp(ts *timestamppb.Timestamp) (time.Time, bool) {
	if ts == nil || !ts.IsValid() {
		return time.Time{}, false
	}

	return ts.AsTime(), true
}
