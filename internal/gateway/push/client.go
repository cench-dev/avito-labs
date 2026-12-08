package push

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/cench-dev/avito-labs/internal/generated/push/v1"
	"github.com/cench-dev/avito-labs/internal/observability"
)

type Client struct {
	conn    *grpc.ClientConn
	client  pb.PushServiceClient
	timeout time.Duration
	metrics *observability.GRPCClientMetrics
	logger  *slog.Logger
}

func NewClient(addr string, timeout time.Duration, metrics *observability.GRPCClientMetrics, logger *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create push gRPC connection: %w", err)
	}

	return &Client{
		conn:    conn,
		client:  pb.NewPushServiceClient(conn),
		timeout: timeout,
		metrics: metrics,
		logger:  logger,
	}, nil
}

func (c *Client) Send(ctx context.Context, tripID, driverID string) error {
	tracer := otel.Tracer("trip-service/push")
	ctx, span := tracer.Start(ctx, "push.send")
	defer span.End()

	span.SetAttributes(
		attribute.String("trip.id", tripID),
		attribute.String("driver.id", driverID),
	)

	requestID, err := newRequestID()
	if err != nil {
		return fmt.Errorf("generate push request id: %w", err)
	}

	metricCtx := ctx

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	startedAt := time.Now()
	code := codes.OK.String()

	defer func() {
		if c.metrics != nil {
			c.metrics.RecordRequestDuration(metricCtx, time.Since(startedAt), "/tripgo.push.v1.PushService/SendPush", code)
		}
	}()

	_, err = c.client.SendPush(ctx, &pb.SendPushRequest{
		RequestId:   requestID,
		RecipientId: driverID,
		Kind:        pb.PushKind_PUSH_KIND_REQUEST_POSITION,
		Data: map[string]string{
			"trip_id": tripID,
		},
	})
	if err != nil {
		grpcCode := status.Code(err)
		code = grpcCode.String()

		span.RecordError(err)
		span.SetAttributes(attribute.String("rpc.grpc.status_code", code))

		logAttrs := []any{
			"error", err,
			"grpc_code", code,
			"trip_id", tripID,
			"driver_id", driverID,
		}

		switch grpcCode {
		case codes.Unavailable:
			c.logger.Warn("Push Service unavailable", logAttrs...)
		case codes.DeadlineExceeded:
			c.logger.Warn("Push Service request timed out", logAttrs...)
		case codes.ResourceExhausted:
			c.logger.Warn("Push Service resource exhausted", logAttrs...)
		default:
			c.logger.Error("Push request failed", logAttrs...)
		}

		return fmt.Errorf("push gRPC %s: %w", code, err)
	}

	return nil
}

func (c *Client) Close() {
	if c.conn != nil {
		_ = c.conn.Close()
	}
}

func newRequestID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
