package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	kafkago "github.com/segmentio/kafka-go"

	"github.com/cench-dev/avito-labs/internal/model"
	"github.com/cench-dev/avito-labs/internal/observability"
)

const (
	tripCompletedEvent = "trip.completed"
	jsonContentType    = "application/json"
)

type TripCompletedEvent struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	TripID     string    `json:"trip_id"`
	UserID     string    `json:"user_id"`
	DriverID   string    `json:"driver_id"`
	Price      int64     `json:"price"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
}

type messageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafkago.Message) error
	Close() error
}

type Producer struct {
	writer  messageWriter
	topic   string
	metrics *observability.EventMetrics
	logger  *slog.Logger
}

func NewProducer(brokers []string, topic string, metrics *observability.EventMetrics, logger *slog.Logger) *Producer {
	return &Producer{
		writer: &kafkago.Writer{
			Addr:         kafkago.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafkago.Hash{},
			RequiredAcks: kafkago.RequireAll,
			Async:        false,
		},
		topic:   topic,
		metrics: metrics,
		logger:  logger,
	}
}

func (p *Producer) PublishTripCompleted(ctx context.Context, trip model.Trip) (err error) {
	startedAt := time.Now()
	result := "error"

	defer func() {
		if p.metrics != nil {
			p.metrics.RecordPublish(
				ctx,
				time.Since(startedAt),
				p.topic,
				tripCompletedEvent,
				result,
			)
		}

		if err != nil && p.logger != nil {
			p.logger.Error(
				"failed to publish trip completed event",
				"error", err,
				"trip_id", trip.ID,
				"event_type", tripCompletedEvent,
			)
		}
	}()

	if trip.FinishedAt == nil {
		return fmt.Errorf("trip %s has no finished_at timestamp", trip.ID)
	}

	event := TripCompletedEvent{
		EventID:    uuid.NewString(),
		EventType:  tripCompletedEvent,
		TripID:     trip.ID,
		UserID:     trip.UserID,
		DriverID:   trip.DriverID,
		Price:      trip.Price,
		StartedAt:  trip.StartedAt,
		FinishedAt: *trip.FinishedAt,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal trip completed event: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafkago.Message{
		Key:   []byte(event.TripID),
		Value: payload,
		Headers: []kafkago.Header{
			{Key: "event_type", Value: []byte(tripCompletedEvent)},
			{Key: "event_id", Value: []byte(event.EventID)},
			{Key: "content-type", Value: []byte(jsonContentType)},
		},
	})
	if err != nil {
		return fmt.Errorf("publish trip completed event: %w", err)
	}

	result = "ok"
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
