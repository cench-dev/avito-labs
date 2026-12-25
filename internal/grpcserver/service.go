package grpcserver

import (
	tripv1 "github.com/cench-dev/avito-labs/internal/generated/trip/v1"
)

type Service struct {
	tripv1.UnimplementedTripServiceServer

	creator   TripCreator
	getter    TripGetter
	finisher  TripFinisher
	positions PositionUseCase
	worker    PositionCanceler
}

func NewService(creator TripCreator, getter TripGetter, finisher TripFinisher, positions PositionUseCase, worker PositionCanceler) *Service {
	return &Service{
		creator:   creator,
		getter:    getter,
		finisher:  finisher,
		positions: positions,
		worker:    worker,
	}
}
