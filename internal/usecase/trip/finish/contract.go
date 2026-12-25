package finish

import (
	"context"
	"time"

	"github.com/cench-dev/avito-labs/internal/model"
)

type tripRepository interface {
	GetTrip(ctx context.Context, id string) (model.Trip, error)
	FinishTrip(ctx context.Context, tripID string, finishedAt time.Time) error
	CreateTripStatusHistory(ctx context.Context, history model.TripStatusHistory) error
}

type txManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type businessMetrics interface {
	RecordTripCompleted(ctx context.Context)
}

type eventPublisher interface {
	PublishTripCompleted(ctx context.Context, trip model.Trip) error
}

//go:generate go run go.uber.org/mock/mockgen -source=contract.go -destination=mocks_test.go -package=finish
