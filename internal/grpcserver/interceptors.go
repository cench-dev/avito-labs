package grpcserver

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"go.opentelemetry.io/otel"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	grpccodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/cench-dev/avito-labs/internal/observability"
)

func UnaryInterceptors(logger *slog.Logger, metrics *observability.GRPCMetrics) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (response any, err error) {
		start := time.Now()

		metrics.AddActiveRequest(ctx, 1)
		defer metrics.AddActiveRequest(ctx, -1)

		tracer := otel.Tracer("trip-service/grpc")
		ctx, span := tracer.Start(ctx, info.FullMethod)
		defer span.End()

		defer func() {
			if recovered := recover(); recovered != nil {
				err = status.Error(grpccodes.Internal, "internal server error")
				logger.Error(
					"panic recovered in gRPC handler",
					"method", info.FullMethod,
					"panic", recovered,
					"stack", string(debug.Stack()),
				)
			}

			code := status.Code(err)
			if err != nil {
				span.RecordError(err)
				span.SetStatus(otelcodes.Error, code.String())
			}

			metrics.RecordRequestDuration(
				ctx,
				time.Since(start),
				info.FullMethod,
				code.String(),
			)

			spanContext := trace.SpanContextFromContext(ctx)
			logger.Info(
				"gRPC request handled",
				"method", info.FullMethod,
				"code", code.String(),
				"duration_ms", float64(time.Since(start).Microseconds())/1000,
				"trace_id", spanContext.TraceID().String(),
			)
		}()

		response, err = handler(ctx, req)
		return response, err
	}
}
