package main

import (
	"go.opentelemetry.io/otel/metric"

	"github.com/cench-dev/avito-labs/internal/observability"
)

type serviceMetrics struct {
	business   *observability.BusinessMetrics
	http       *observability.HTTPMetrics
	grpc       *observability.GRPCMetrics
	grpcClient *observability.GRPCClientMetrics
	position   *observability.PositionMetrics
	event      *observability.EventMetrics
	command    *observability.CommandMetrics
}

func initMetrics(provider metric.MeterProvider) (*serviceMetrics, error) {
	m := &serviceMetrics{}
	var err error

	m.business, err = observability.NewBusinessMetrics(provider)
	if err != nil {
		return nil, err
	}

	m.http, err = observability.NewHTTPMetrics(provider)
	if err != nil {
		return nil, err
	}

	m.grpc, err = observability.NewGRPCMetrics(provider)
	if err != nil {
		return nil, err
	}

	m.grpcClient, err = observability.NewGRPCClientMetrics(provider)
	if err != nil {
		return nil, err
	}

	m.position, err = observability.NewPositionMetrics(provider)
	if err != nil {
		return nil, err
	}

	m.event, err = observability.NewEventMetrics(provider)
	if err != nil {
		return nil, err
	}

	m.command, err = observability.NewCommandMetrics(provider)
	if err != nil {
		return nil, err
	}

	return m, nil
}
