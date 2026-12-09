package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr                string
	LogLevel                string
	ShutdownTimeout         time.Duration
	DatabaseURL             string
	DatabaseMaxConns        int32
	DatabaseMinConns        int32
	DatabaseMaxConnLifetime time.Duration
	DatabaseConnectTimeout  time.Duration
	DatabaseQueryTimeout    time.Duration
	OTLPEndpoint            string
	OTLPProtocol            string
	TracesSampler           string
	PositionCheckInterval   time.Duration
	PositionStaleAfter      time.Duration
	PositionWorkers         int
	PositionQueueSize       int
	PushHTTPURL             string
	PushAdminURL            string
	PushRequestTimeout      time.Duration
	GRPCAddr                string
	PushGRPCAddr            string
	BrokerBrokers           string
	TripEventsTopic         string
	TripCommandsTopic       string
	TripCommandsDLQTopic    string
	ConsumerGroup           string
}

func Load() (Config, error) {
	httpAddress, err := requiredString("HTTP_ADDR")
	if err != nil {
		return Config{}, err
	}

	logLevel, err := requiredString("LOG_LEVEL")
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := requiredTime("SHUTDOWN_TIMEOUT")
	if err != nil {
		return Config{}, err
	}

	databaseURL, err := requiredString("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}

	databaseMaxConns, err := requiredInt("DATABASE_MAX_CONNS")
	if err != nil {
		return Config{}, err
	}

	databaseMinConns, err := requiredInt("DATABASE_MIN_CONNS")
	if err != nil {
		return Config{}, err
	}

	databaseMaxConnLifetime, err := requiredTime("DATABASE_MAX_CONN_LIFETIME")
	if err != nil {
		return Config{}, err
	}

	databaseConnectTimeout, err := requiredTime("DATABASE_CONNECT_TIMEOUT")
	if err != nil {
		return Config{}, err
	}

	databaseQueryTimeout, err := requiredTime("DATABASE_QUERY_TIMEOUT")
	if err != nil {
		return Config{}, err
	}

	otlpEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")

	otlpProtocol := os.Getenv("OTEL_EXPORTER_OTLP_PROTOCOL")
	if otlpProtocol == "" {
		otlpProtocol = "grpc"
	}

	tracesSampler := os.Getenv("OTEL_TRACES_SAMPLER")
	if tracesSampler == "" {
		tracesSampler = "parentbased_always_on"
	}

	positionCheckInterval, err := getEnvTime("POSITION_CHECK_INTERVAL", 30*time.Second)
	if err != nil {
		return Config{}, err
	}

	positionStaleAfter, err := getEnvTime("POSITION_STALE_AFTER", 60*time.Second)
	if err != nil {
		return Config{}, err
	}

	positionWorkers, err := getEnvInt("POSITION_WORKERS", 4)
	if err != nil {
		return Config{}, err
	}

	positionQueueSize, err := getEnvInt("POSITION_QUEUE_SIZE", 100)
	if err != nil {
		return Config{}, err
	}

	pushRequestTimeout, err := getEnvTime("PUSH_REQUEST_TIMEOUT", time.Second)
	if err != nil {
		return Config{}, err
	}

	pushHTTPURL := getEnvString("PUSH_HTTP_URL", "http://localhost:8090")
	pushAdminURL := getEnvString("PUSH_ADMIN_URL", "http://localhost:8091")
	grpcAddr := getEnvString("GRPC_ADDR", ":9091")
	pushGRPCAddr := getEnvString("PUSH_GRPC_ADDR", "localhost:9095")
	brokerBrokers := getEnvString("BROKER_BROKERS", "localhost:19092")
	tripEventsTopic := getEnvString("TRIP_EVENTS_TOPIC", "trip.events.v1")
	tripCommandsTopic := getEnvString("TRIP_COMMANDS_TOPIC", "trip.commands.v1")
	tripCommandsDLQTopic := getEnvString("TRIP_COMMANDS_DLQ_TOPIC", "trip.commands.v1.dlq")
	consumerGroup := getEnvString("CONSUMER_GROUP", "trip-service")

	return Config{
		HTTPAddr:                httpAddress,
		LogLevel:                logLevel,
		ShutdownTimeout:         shutdownTimeout,
		DatabaseURL:             databaseURL,
		DatabaseMaxConns:        databaseMaxConns,
		DatabaseMinConns:        databaseMinConns,
		DatabaseMaxConnLifetime: databaseMaxConnLifetime,
		DatabaseConnectTimeout:  databaseConnectTimeout,
		DatabaseQueryTimeout:    databaseQueryTimeout,
		OTLPEndpoint:            otlpEndpoint,
		OTLPProtocol:            otlpProtocol,
		TracesSampler:           tracesSampler,
		PositionCheckInterval:   positionCheckInterval,
		PositionStaleAfter:      positionStaleAfter,
		PositionWorkers:         positionWorkers,
		PositionQueueSize:       positionQueueSize,
		PushRequestTimeout:      pushRequestTimeout,
		PushHTTPURL:             pushHTTPURL,
		PushAdminURL:            pushAdminURL,
		GRPCAddr:                grpcAddr,
		PushGRPCAddr:            pushGRPCAddr,
		BrokerBrokers:           brokerBrokers,
		TripEventsTopic:         tripEventsTopic,
		TripCommandsTopic:       tripCommandsTopic,
		TripCommandsDLQTopic:    tripCommandsDLQTopic,
		ConsumerGroup:           consumerGroup,
	}, nil
}

func requiredString(param string) (string, error) {
	value := os.Getenv(param)
	if value == "" {
		return "", fmt.Errorf("%s is required", param)
	}

	return value, nil
}

func requiredInt(param string) (int32, error) {
	value, err := requiredString(param)
	if err != nil {
		return 0, err
	}

	result, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be int: %w", param, err)
	}

	return int32(result), nil
}

func requiredTime(param string) (time.Duration, error) {
	value, err := requiredString(param)
	if err != nil {
		return 0, err
	}

	result, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be time: %w", param, err)
	}

	return result, nil
}

func getEnvTime(param string, defaultValue time.Duration) (time.Duration, error) {
	value := os.Getenv(param)
	if value == "" {
		return defaultValue, nil
	}

	result, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be time: %w", param, err)
	}

	return result, nil
}

func getEnvInt(param string, defaultValue int) (int, error) {
	value := os.Getenv(param)
	if value == "" {
		return defaultValue, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be int: %w", param, err)
	}

	return result, nil
}

func getEnvString(param, defaultValue string) string {
	value := os.Getenv(param)
	if value == "" {
		return defaultValue
	}

	return value
}
