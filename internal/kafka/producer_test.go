package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"

	"github.com/cench-dev/avito-labs/internal/model"
)

const testTripID = "trip-123"

type mockWriter struct {
	messages []kafkago.Message
	err      error
}

func (m *mockWriter) WriteMessages(_ context.Context, msgs ...kafkago.Message) error {
	m.messages = append(m.messages, msgs...)
	return m.err
}

func (m *mockWriter) Close() error {
	return nil
}

func TestPublishTripCompleted(t *testing.T) {
	finishedAt := time.Now().UTC()
	trip := model.Trip{
		ID:         testTripID,
		UserID:     "user-123",
		DriverID:   "driver-123",
		Price:      500,
		StartedAt:  finishedAt.Add(-time.Hour),
		FinishedAt: &finishedAt,
	}

	writer := &mockWriter{}
	producer := &Producer{
		writer: writer,
		topic:  "trip.events.v1",
		logger: slog.Default(),
	}

	err := producer.PublishTripCompleted(context.Background(), trip)

	require.NoError(t, err)
	require.Len(t, writer.messages, 1)

	message := writer.messages[0]
	require.Equal(t, []byte(trip.ID), message.Key)

	var event TripCompletedEvent
	require.NoError(t, json.Unmarshal(message.Value, &event))
	require.NotEmpty(t, event.EventID)
	require.Equal(t, "trip.completed", event.EventType)
	require.Equal(t, trip.ID, event.TripID)
	require.Equal(t, trip.UserID, event.UserID)
	require.Equal(t, trip.DriverID, event.DriverID)
	require.Equal(t, trip.Price, event.Price)

	headers := make(map[string]string)
	for _, header := range message.Headers {
		headers[header.Key] = string(header.Value)
	}

	require.Equal(t, "trip.completed", headers["event_type"])
	require.Equal(t, event.EventID, headers["event_id"])
	require.Equal(t, "application/json", headers["content-type"])
}

func TestPublishTripCompletedWithoutFinishedAt(t *testing.T) {
	writer := &mockWriter{}
	producer := &Producer{
		writer: writer,
		logger: slog.Default(),
	}

	err := producer.PublishTripCompleted(context.Background(), model.Trip{
		ID: testTripID,
	})

	require.Error(t, err)
	require.Empty(t, writer.messages)
}

func TestPublishTripCompletedWriterError(t *testing.T) {
	writerErr := errors.New("broker unavailable")
	writer := &mockWriter{err: writerErr}
	producer := &Producer{
		writer: writer,
		logger: slog.Default(),
	}

	finishedAt := time.Now()
	err := producer.PublishTripCompleted(context.Background(), model.Trip{
		ID:         testTripID,
		FinishedAt: &finishedAt,
	})

	require.ErrorIs(t, err, writerErr)
}
