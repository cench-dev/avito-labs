package observability

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type BusinessMetrics struct {
	tripsCreated   metric.Int64Counter
	tripsCompleted metric.Int64Counter
}

func NewBusinessMetrics(meterProvider metric.MeterProvider) (*BusinessMetrics, error) {
	meter := meterProvider.Meter("trip-service/business")

	tripsCreated, err := meter.Int64Counter(
		"tripgo.trips.created",
		metric.WithDescription("Number of successfully created trips"),
	)
	if err != nil {
		return nil, fmt.Errorf("create trips created counter: %w", err)
	}

	tripsCompleted, err := meter.Int64Counter(
		"tripgo.trips.completed",
		metric.WithDescription("Number of successfully completed trips"),
	)
	if err != nil {
		return nil, fmt.Errorf("create trips completed counter: %w", err)
	}

	return &BusinessMetrics{
		tripsCreated:   tripsCreated,
		tripsCompleted: tripsCompleted,
	}, nil
}

func (m *BusinessMetrics) RecordTripCreated(ctx context.Context) {
	m.tripsCreated.Add(ctx, 1)
}

func (m *BusinessMetrics) RecordTripCompleted(ctx context.Context) {
	m.tripsCompleted.Add(ctx, 1)
}

type HTTPMetrics struct {
	requestDuration metric.Float64Histogram
	activeRequests  metric.Int64UpDownCounter
}

func NewHTTPMetrics(meterProvider metric.MeterProvider) (*HTTPMetrics, error) {
	meter := meterProvider.Meter("trip-service/http")

	requestDuration, err := meter.Float64Histogram(
		"http.server.request.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of HTTP server requests"),
	)
	if err != nil {
		return nil, fmt.Errorf("create HTTP request duration histogram: %w", err)
	}

	activeRequests, err := meter.Int64UpDownCounter(
		"http.server.active_requests",
		metric.WithDescription("Number of active HTTP requests"),
	)
	if err != nil {
		return nil, fmt.Errorf("create HTTP active requests counter: %w", err)
	}

	return &HTTPMetrics{
		requestDuration: requestDuration,
		activeRequests:  activeRequests,
	}, nil
}

func (m *HTTPMetrics) AddActiveRequest(ctx context.Context, delta int64) {
	m.activeRequests.Add(ctx, delta)
}

func (m *HTTPMetrics) RecordRequestDuration(ctx context.Context, duration time.Duration, method, route string, status int) {
	m.requestDuration.Record(
		ctx,
		duration.Seconds(),
		metric.WithAttributes(
			attribute.String("http.request.method", method),
			attribute.String("http.route", route),
			attribute.Int("http.response.status_code", status),
		),
	)
}

type GRPCMetrics struct {
	requestDuration metric.Float64Histogram
	activeRequests  metric.Int64UpDownCounter
}

func NewGRPCMetrics(meterProvider metric.MeterProvider) (*GRPCMetrics, error) {
	meter := meterProvider.Meter("trip-service/grpc")

	requestDuration, err := meter.Float64Histogram(
		"rpc.server.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of gRPC server requests"),
	)
	if err != nil {
		return nil, fmt.Errorf("create gRPC request duration histogram: %w", err)
	}

	activeRequests, err := meter.Int64UpDownCounter(
		"grpc.server.active_requests",
		metric.WithDescription("Number of active gRPC requests"),
	)
	if err != nil {
		return nil, fmt.Errorf("create gRPC active requests counter: %w", err)
	}

	return &GRPCMetrics{
		requestDuration: requestDuration,
		activeRequests:  activeRequests,
	}, nil
}

func (m *GRPCMetrics) AddActiveRequest(ctx context.Context, delta int64) {
	m.activeRequests.Add(ctx, delta)
}

func (m *GRPCMetrics) RecordRequestDuration(ctx context.Context, duration time.Duration, method, code string) {
	m.requestDuration.Record(
		ctx,
		duration.Seconds(),
		metric.WithAttributes(
			attribute.String("rpc.method", method),
			attribute.String("rpc.grpc.status_code", code),
		),
	)
}

type GRPCClientMetrics struct {
	requestDuration metric.Float64Histogram
}

func NewGRPCClientMetrics(meterProvider metric.MeterProvider) (*GRPCClientMetrics, error) {
	meter := meterProvider.Meter("trip-service/grpc-client")

	requestDuration, err := meter.Float64Histogram(
		"rpc.client.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of outgoing gRPC requests"),
	)
	if err != nil {
		return nil, fmt.Errorf("create gRPC client request duration histogram: %w", err)
	}

	return &GRPCClientMetrics{
		requestDuration: requestDuration,
	}, nil
}

func (m *GRPCClientMetrics) RecordRequestDuration(ctx context.Context, duration time.Duration, method, code string) {
	m.requestDuration.Record(
		ctx,
		duration.Seconds(),
		metric.WithAttributes(
			attribute.String("rpc.method", method),
			attribute.String("rpc.grpc.status_code", code),
		),
	)
}

type EventMetrics struct {
	publishDuration metric.Float64Histogram
	eventsPublished metric.Int64Counter
}

func NewEventMetrics(meterProvider metric.MeterProvider) (*EventMetrics, error) {
	meter := meterProvider.Meter("trip-service/kafka")

	publishDuration, err := meter.Float64Histogram(
		"messaging.publish.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of Kafka message publishing"),
	)
	if err != nil {
		return nil, fmt.Errorf("create messaging publish duration histogram: %w", err)
	}

	eventsPublished, err := meter.Int64Counter(
		"tripgo.events.published",
		metric.WithDescription("Number of published trip events"),
	)
	if err != nil {
		return nil, fmt.Errorf("create published events counter: %w", err)
	}

	return &EventMetrics{
		publishDuration: publishDuration,
		eventsPublished: eventsPublished,
	}, nil
}

func (m *EventMetrics) RecordPublish(ctx context.Context, duration time.Duration, destination, eventType, result string) {
	m.publishDuration.Record(
		ctx,
		duration.Seconds(),
		metric.WithAttributes(
			attribute.String("messaging.destination.name", destination),
		),
	)

	m.eventsPublished.Add(
		ctx,
		1,
		metric.WithAttributes(
			attribute.String("event_type", eventType),
			attribute.String("result", result),
		),
	)
}

type CommandMetrics struct {
	commandsProcessed metric.Int64Counter
	consumerLag       metric.Int64Gauge
}

func NewCommandMetrics(meterProvider metric.MeterProvider) (*CommandMetrics, error) {
	meter := meterProvider.Meter("trip-service/kafka")

	commandsProcessed, err := meter.Int64Counter(
		"tripgo.commands.consumed",
		metric.WithDescription("Number of consumed Kafka commands"),
	)
	if err != nil {
		return nil, fmt.Errorf("create consumed commands counter: %w", err)
	}

	consumerLag, err := meter.Int64Gauge(
		"tripgo.consumer.lag",
		metric.WithDescription("Number of unread Kafka messages"),
	)
	if err != nil {
		return nil, fmt.Errorf("create consumer lag gauge: %w", err)
	}

	return &CommandMetrics{
		commandsProcessed: commandsProcessed,
		consumerLag:       consumerLag,
	}, nil
}

func (m *CommandMetrics) RecordCommandProcessed(ctx context.Context, result string) {
	m.commandsProcessed.Add(
		ctx,
		1,
		metric.WithAttributes(attribute.String("result", result)),
	)
}

func (m *CommandMetrics) RecordConsumerLag(ctx context.Context, lag int64) {
	m.consumerLag.Record(ctx, lag)
}
