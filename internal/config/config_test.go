package config

import (
	"testing"
	"time"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()

	values := map[string]string{
		"HTTP_ADDR":                  ":8080",
		"LOG_LEVEL":                  "debug",
		"SHUTDOWN_TIMEOUT":           "10s",
		"DATABASE_URL":               "postgres://localhost:5432/test",
		"DATABASE_MAX_CONNS":         "10",
		"DATABASE_MIN_CONNS":         "2",
		"DATABASE_MAX_CONN_LIFETIME": "1h",
		"DATABASE_CONNECT_TIMEOUT":   "5s",
		"DATABASE_QUERY_TIMEOUT":     "3s",
		"POSITION_CHECK_INTERVAL":    "",
		"POSITION_STALE_AFTER":       "",
		"POSITION_WORKERS":           "",
		"POSITION_QUEUE_SIZE":        "",
		"PUSH_HTTP_URL":              "",
		"PUSH_ADMIN_URL":             "",
		"PUSH_REQUEST_TIMEOUT":       "",
		"GRPC_ADDR":                  "",
		"PUSH_GRPC_ADDR":             "",
		"BROKER_BROKERS":             "",
		"TRIP_EVENTS_TOPIC":          "",
		"TRIP_COMMANDS_TOPIC":        "",
		"TRIP_COMMANDS_DLQ_TOPIC":    "",
		"CONSUMER_GROUP":             "",
	}

	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestLoadPositionDefaults(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.PositionCheckInterval != 30*time.Second {
		t.Errorf("PositionCheckInterval = %v, want 30s", cfg.PositionCheckInterval)
	}
	if cfg.PositionStaleAfter != 60*time.Second {
		t.Errorf("PositionStaleAfter = %v, want 60s", cfg.PositionStaleAfter)
	}
	if cfg.PositionWorkers != 4 {
		t.Errorf("PositionWorkers = %d, want 4", cfg.PositionWorkers)
	}
	if cfg.PositionQueueSize != 100 {
		t.Errorf("PositionQueueSize = %d, want 100", cfg.PositionQueueSize)
	}
	if cfg.PushHTTPURL != "http://localhost:8090" {
		t.Errorf("PushHTTPURL = %q, want default URL", cfg.PushHTTPURL)
	}
	if cfg.PushAdminURL != "http://localhost:8091" {
		t.Errorf("PushAdminURL = %q, want default URL", cfg.PushAdminURL)
	}
	if cfg.PushRequestTimeout != time.Second {
		t.Errorf("PushRequestTimeout = %v, want 1s", cfg.PushRequestTimeout)
	}

	if cfg.GRPCAddr != ":9091" {
		t.Errorf("GRPCAddr = %q, want :9091", cfg.GRPCAddr)
	}
	if cfg.PushGRPCAddr != "localhost:9095" {
		t.Errorf("PushGRPCAddr = %q, want localhost:9095", cfg.PushGRPCAddr)
	}
	if cfg.BrokerBrokers != "localhost:19092" {
		t.Errorf("BrokerBrokers = %q, want localhost:19092", cfg.BrokerBrokers)
	}
	if cfg.TripEventsTopic != "trip.events.v1" {
		t.Errorf("TripEventsTopic = %q, want trip.events.v1", cfg.TripEventsTopic)
	}
	if cfg.TripCommandsTopic != "trip.commands.v1" {
		t.Errorf("TripCommandsTopic = %q, want trip.commands.v1", cfg.TripCommandsTopic)
	}
	if cfg.TripCommandsDLQTopic != "trip.commands.v1.dlq" {
		t.Errorf("TripCommandsDLQTopic = %q, want trip.commands.v1.dlq", cfg.TripCommandsDLQTopic)
	}
	if cfg.ConsumerGroup != "trip-service" {
		t.Errorf("ConsumerGroup = %q, want trip-service", cfg.ConsumerGroup)
	}
}

func TestLoadPositionOverrides(t *testing.T) {
	setRequiredEnv(t)

	t.Setenv("POSITION_CHECK_INTERVAL", "15s")
	t.Setenv("POSITION_STALE_AFTER", "45s")
	t.Setenv("POSITION_WORKERS", "8")
	t.Setenv("POSITION_QUEUE_SIZE", "200")
	t.Setenv("PUSH_HTTP_URL", "http://push:8090")
	t.Setenv("PUSH_ADMIN_URL", "http://push:8091")
	t.Setenv("PUSH_REQUEST_TIMEOUT", "2s")
	t.Setenv("GRPC_ADDR", ":9092")
	t.Setenv("PUSH_GRPC_ADDR", "push:9095")
	t.Setenv("BROKER_BROKERS", "redpanda:9092")
	t.Setenv("TRIP_EVENTS_TOPIC", "events.test")
	t.Setenv("TRIP_COMMANDS_TOPIC", "commands.test")
	t.Setenv("TRIP_COMMANDS_DLQ_TOPIC", "commands.test.dlq")
	t.Setenv("CONSUMER_GROUP", "test-consumer")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.PositionCheckInterval != 15*time.Second ||
		cfg.PositionStaleAfter != 45*time.Second ||
		cfg.PositionWorkers != 8 ||
		cfg.PositionQueueSize != 200 ||
		cfg.PushHTTPURL != "http://push:8090" ||
		cfg.PushAdminURL != "http://push:8091" ||
		cfg.PushRequestTimeout != 2*time.Second ||
		cfg.GRPCAddr != ":9092" ||
		cfg.PushGRPCAddr != "push:9095" ||
		cfg.BrokerBrokers != "redpanda:9092" ||
		cfg.TripEventsTopic != "events.test" ||
		cfg.TripCommandsTopic != "commands.test" ||
		cfg.TripCommandsDLQTopic != "commands.test.dlq" ||
		cfg.ConsumerGroup != "test-consumer" {
		t.Errorf("unexpected config values: %+v", cfg)
	}
}
