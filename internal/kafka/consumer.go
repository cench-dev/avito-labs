package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	kafkago "github.com/segmentio/kafka-go"

	"github.com/cench-dev/avito-labs/internal/model"
	"github.com/cench-dev/avito-labs/internal/observability"
)

var errDuplicateCommand = errors.New("duplicate command")

type tripCommandCreator interface {
	CreateFromCommand(ctx context.Context, commandID string, trip model.Trip) (bool, error)
}

type Consumer struct {
	reader  *kafkago.Reader
	creator tripCommandCreator
	logger  *slog.Logger
	dlq     *DLQProducer
	metrics *observability.CommandMetrics
}

func NewConsumer(brokers []string, topic, groupID string, creator tripCommandCreator, logger *slog.Logger, dlq *DLQProducer, metrics *observability.CommandMetrics) *Consumer {
	return &Consumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers:        brokers,
			Topic:          topic,
			GroupID:        groupID,
			CommitInterval: 0,
			MinBytes:       1,
			MaxBytes:       10e6,
		}),
		creator: creator,
		logger:  logger,
		dlq:     dlq,
		metrics: metrics,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch Kafka message: %w", err)
		}
		processCtx, cancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)

		processErr := c.process(processCtx, message)

		if c.metrics != nil {
			c.metrics.RecordConsumerLag(processCtx, 0)
		}
		result := "ok"

		if errors.Is(processErr, errDuplicateCommand) {
			result = "duplicate"
		} else if processErr != nil {
			result = "dlq"

			c.logger.Error(
				"failed to process Kafka command, sending to DLQ",
				"error", processErr,
				"topic", message.Topic,
				"partition", message.Partition,
				"offset", message.Offset,
			)

			if dlqErr := c.dlq.Publish(processCtx, message, processErr); dlqErr != nil {
				c.logger.Error("failed to publish Kafka message to DLQ", "error", dlqErr)
				cancel()
				return fmt.Errorf("publish to DLQ: %w", dlqErr)
			}
		}

		if c.metrics != nil {
			c.metrics.RecordCommandProcessed(processCtx, result)
		}

		if err := c.reader.CommitMessages(processCtx, message); err != nil {
			cancel()
			return fmt.Errorf("commit Kafka message: %w", err)
		}

		cancel()
	}
}

func (c *Consumer) process(ctx context.Context, message kafkago.Message) error {
	var command CreateTripCommand

	if err := json.Unmarshal(message.Value, &command); err != nil {
		return fmt.Errorf("decode command: %w", err)
	}

	if err := command.Validate(); err != nil {
		return err
	}

	trip := model.Trip{
		ID:             command.TripID,
		UserID:         command.UserID,
		DriverID:       command.DriverID,
		StartLatitude:  command.StartPoint.Latitude,
		StartLongitude: command.StartPoint.Longitude,
		EndLatitude:    command.EndPoint.Latitude,
		EndLongitude:   command.EndPoint.Longitude,
		Price:          command.Price,
		Status:         "active",
		StartedAt:      time.Now(),
	}

	created, err := c.creator.CreateFromCommand(ctx, command.CommandID, trip)
	if err != nil {
		return fmt.Errorf("create trip from command: %w", err)
	}

	if !created {
		c.logger.Info("duplicate Kafka command ignored", "command_id", command.CommandID)
		return errDuplicateCommand
	}

	return nil
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
