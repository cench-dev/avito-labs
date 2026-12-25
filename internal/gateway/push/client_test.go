package push

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/cench-dev/avito-labs/internal/generated/push/v1"
)

type testPushServer struct {
	pb.UnimplementedPushServiceServer
	request *pb.SendPushRequest
	err     error
}

func (s *testPushServer) SendPush(_ context.Context, req *pb.SendPushRequest) (*pb.SendPushResponse, error) {
	s.request = req
	if s.err != nil {
		return nil, s.err
	}
	return &pb.SendPushResponse{
		MessageId:  "message-123",
		AcceptedAt: nil,
	}, nil
}

func startTestServer(t *testing.T, srv *testPushServer) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterPushServiceServer(server, srv)

	go func() {
		_ = server.Serve(listener)
	}()

	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})

	return listener.Addr().String()
}

func TestClientSendSuccess(t *testing.T) {
	pushServer := &testPushServer{}
	client, err := NewClient(startTestServer(t, pushServer), time.Second, nil, slog.Default())
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()

	if err := client.Send(context.Background(), "trip-123", "driver-123"); err != nil {
		t.Fatalf("Send(): %v", err)
	}

	req := pushServer.request
	if req == nil {
		t.Fatal("SendPush was not called")
	}
	if req.RequestId == "" {
		t.Error("request_id is empty")
	}
	if req.RecipientId != "driver-123" {
		t.Errorf("recipient_id = %q, want driver-123", req.RecipientId)
	}
	if req.Kind != pb.PushKind_PUSH_KIND_REQUEST_POSITION {
		t.Errorf("kind = %v, want REQUEST_POSITION", req.Kind)
	}
	if req.Data["trip_id"] != "trip-123" {
		t.Errorf("data.trip_id = %q, want trip-123", req.Data["trip_id"])
	}
}

func TestClientSendGRPCError(t *testing.T) {
	for _, code := range []codes.Code{
		codes.Unavailable,
		codes.DeadlineExceeded,
		codes.ResourceExhausted,
	} {
		t.Run(code.String(), func(t *testing.T) {
			pushServer := &testPushServer{
				err: status.Error(code, "test error"),
			}
			client, err := NewClient(startTestServer(t, pushServer), time.Second, nil, slog.Default())
			if err != nil {
				t.Fatalf("NewClient(): %v", err)
			}
			defer client.Close()

			err = client.Send(context.Background(), "trip-123", "driver-123")
			if status.Code(err) != code {
				t.Errorf("status.Code() = %v, want %v; error: %v", status.Code(err), code, err)
			}
		})
	}
}

func TestClientSendTimeout(t *testing.T) {
	pushServer := &testPushServer{}
	client, err := NewClient(startTestServer(t, pushServer), time.Nanosecond, nil, slog.Default())
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}
	defer client.Close()

	err = client.Send(context.Background(), "trip-123", "driver-123")
	if status.Code(err) != codes.DeadlineExceeded {
		t.Errorf("status.Code() = %v, want DeadlineExceeded; error: %v", status.Code(err), err)
	}
}
