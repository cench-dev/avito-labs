package grpcserver

import (
	"context"
	"time"

	"github.com/cench-dev/avito-labs/internal/model"
)

type TripCreator interface {
	Create(ctx context.Context, trip model.Trip) error
}

type TripGetter interface {
	Get(ctx context.Context, tripID string) (model.Trip, error)
}

type TripFinisher interface {
	Finish(ctx context.Context, tripID string, finishedAt time.Time) error
}

type PositionUseCase interface {
	Create(ctx context.Context, position model.TripPosition) (int64, error)
	Get(ctx context.Context, tripID string) ([]model.TripPosition, error)
}

type PositionCanceler interface {
	Cancel(tripID string)
}
