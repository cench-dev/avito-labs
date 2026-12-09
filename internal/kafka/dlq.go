package kafka

import (
	"context"
	"fmt"
	"strconv"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type DLQProducer struct {
	writer *kafkago.Writer
}

func NewDLQProducer(brokers []string, topic string) *DLQProducer {
	return &DLQProducer{
		writer: &kafkago.Writer{
			Addr:         kafkago.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafkago.Hash{},
			RequiredAcks: kafkago.RequireAll,
			Async:        false,
		},
	}
}

func (p *DLQProducer) Publish(
	ctx context.Context,
	message kafkago.Message,
	processErr error,
) error {
	headers := append([]kafkago.Header{}, message.Headers...)

	headers = append(headers,
		kafkago.Header{Key: "dlq.reason", Value: []byte("processing_failed")},
		kafkago.Header{Key: "dlq.error", Value: []byte(processErr.Error())},
		kafkago.Header{Key: "dlq.original_topic", Value: []byte(message.Topic)},
		kafkago.Header{Key: "dlq.original_partition", Value: []byte(strconv.Itoa(message.Partition))},
		kafkago.Header{Key: "dlq.original_offset", Value: []byte(strconv.FormatInt(message.Offset, 10))},
		kafkago.Header{Key: "dlq.occurred_at", Value: []byte(time.Now().UTC().Format(time.RFC3339Nano))},
	)

	err := p.writer.WriteMessages(ctx, kafkago.Message{
		Key:     message.Key,
		Value:   message.Value,
		Headers: headers,
	})
	if err != nil {
		return fmt.Errorf("publish message to DLQ: %w", err)
	}

	return nil
}

func (p *DLQProducer) Close() error {
	return p.writer.Close()
}
