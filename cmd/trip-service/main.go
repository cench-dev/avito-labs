package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/cench-dev/avito-labs/internal/config"
	"github.com/cench-dev/avito-labs/internal/gateway/push"
	"github.com/cench-dev/avito-labs/internal/grpcserver"
	tripCreate "github.com/cench-dev/avito-labs/internal/http/trip/create"
	tripFinish "github.com/cench-dev/avito-labs/internal/http/trip/finish"
	tripGet "github.com/cench-dev/avito-labs/internal/http/trip/get"
	tripPositions "github.com/cench-dev/avito-labs/internal/http/trip/positions"
	"github.com/cench-dev/avito-labs/internal/httpserver"
	"github.com/cench-dev/avito-labs/internal/kafka"
	"github.com/cench-dev/avito-labs/internal/observability"
	"github.com/cench-dev/avito-labs/internal/postgres"
	"github.com/cench-dev/avito-labs/internal/repository"
	"github.com/cench-dev/avito-labs/internal/txmanager"
	"github.com/cench-dev/avito-labs/internal/usecase/trip/create"
	"github.com/cench-dev/avito-labs/internal/usecase/trip/finish"
	"github.com/cench-dev/avito-labs/internal/usecase/trip/get"
	positionsUseCase "github.com/cench-dev/avito-labs/internal/usecase/trip/positions"
	positionsWorker "github.com/cench-dev/avito-labs/internal/worker/positions"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		return
	}

	logger, err := observability.NewLogger(cfg.LogLevel)
	if err != nil {
		slog.Error("failed to initialize logger", "error", err)
		return
	}

	logger.Info("starting service", "service", "trip-service")

	otel, err := observability.InitOTel(context.Background(), observability.OTelConfig{
		Endpoint: cfg.OTLPEndpoint,
		Protocol: cfg.OTLPProtocol,
		Sampler:  cfg.TracesSampler,
	})
	if err != nil {
		logger.Error("failed to initialize OpenTelemetry", "error", err)
		return
	}

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := otel.Shutdown(ctx); err != nil {
			logger.Error("failed to shutdown OpenTelemetry", "error", err)
		}
	}()

	metrics, err := initMetrics(otel.MeterProvider)
	if err != nil {
		logger.Error("failed to initialize metrics", "error", err)
		return
	}

	eventProducer := kafka.NewProducer(
		strings.Split(cfg.BrokerBrokers, ","),
		cfg.TripEventsTopic,
		metrics.event,
		logger,
	)

	pool, err := postgres.CreatePool(
		context.Background(),
		cfg.DatabaseURL,
		cfg.DatabaseMaxConns,
		cfg.DatabaseMinConns,
		cfg.DatabaseConnectTimeout,
		cfg.DatabaseMaxConnLifetime,
	)
	if err != nil {
		logger.Error("failed to create postgres pool", "error", err)
		return
	}

	tripRepository := repository.NewTripRepository(pool, cfg.DatabaseQueryTimeout)
	txManager := txmanager.NewTxManager(pool)

	createTripUseCase := create.NewUseCase(tripRepository, txManager, metrics.business)
	brokers := strings.Split(cfg.BrokerBrokers, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	dlqProducer := kafka.NewDLQProducer(
		brokers,
		cfg.TripCommandsDLQTopic,
	)

	commandConsumer := kafka.NewConsumer(
		brokers,
		cfg.TripCommandsTopic,
		cfg.ConsumerGroup,
		createTripUseCase,
		logger,
		dlqProducer,
		metrics.command,
	)
	getTripUseCase := get.NewUseCase(tripRepository)
	finishTripUseCase := finish.NewUseCase(tripRepository, txManager, metrics.business, eventProducer)

	createTripHandler := tripCreate.NewHandler(createTripUseCase)
	getTripHandler := tripGet.NewHandler(getTripUseCase)
	finishTripHandler := tripFinish.NewHandler(finishTripUseCase, getTripUseCase)
	positionsUC := positionsUseCase.NewUseCase(tripRepository, txManager, metrics.position)

	pushClient, err := push.NewClient(cfg.PushGRPCAddr, cfg.PushRequestTimeout, metrics.grpcClient, logger)
	if err != nil {
		logger.Error("failed to create push gRPC client", "error", err)
		return
	}

	worker := positionsWorker.NewWorker(
		pushClient,
		cfg.PositionWorkers,
		cfg.PositionQueueSize,
		cfg.PushRequestTimeout,
		metrics.position,
		logger,
	)

	scanner := positionsWorker.NewScanner(
		tripRepository,
		worker,
		cfg.PositionCheckInterval,
		cfg.PositionStaleAfter,
		logger,
		metrics.position,
	)

	positionsHandler := tripPositions.NewHandler(positionsUC, worker)

	grpcService := grpcserver.NewService(
		createTripUseCase,
		getTripUseCase,
		finishTripUseCase,
		positionsUC,
		worker,
	)

	grpcServer, grpcListener, err := grpcserver.NewServer(
		cfg.GRPCAddr,
		grpcService,
		logger,
		metrics.grpc,
	)
	if err != nil {
		logger.Error("failed to create gRPC server", "error", err)
		return
	}

	server := httpserver.NewServer(
		cfg.HTTPAddr,
		10*time.Second,
		10*time.Second,
		10*time.Second,
		10*time.Second,
		pool,
		createTripHandler,
		getTripHandler,
		finishTripHandler,
		metrics.http,
		logger,
		positionsHandler,
	)

	go func() {
		logger.Info("starting gRPC server", "addr", cfg.GRPCAddr)

		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("gRPC server failed", "error", err)
		}
	}()

	go func() {
		err := server.Start()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
		}
	}()

	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})

	go func() {
		defer close(workerDone)
		worker.Run(workerCtx)
	}()

	scannerCtx, stopScanner := context.WithCancel(context.Background())
	scannerDone := make(chan struct{})

	go func() {
		defer close(scannerDone)
		scanner.Run(scannerCtx)
	}()

	consumerCtx, stopConsumer := context.WithCancel(context.Background())
	consumerDone := make(chan struct{})

	go func() {
		defer close(consumerDone)

		if err := commandConsumer.Run(consumerCtx); err != nil {
			logger.Error("Kafka consumer stopped", "error", err)
		}
	}()

	waitForShutdown(cfg.ShutdownTimeout, func(ctx context.Context) {
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("http server shutdown failed", "error", err)
		}

		grpcStopped := make(chan struct{})

		go func() {
			grpcServer.GracefulStop()
			close(grpcStopped)
		}()

		select {
		case <-grpcStopped:
		case <-ctx.Done():
			logger.Warn("gRPC graceful shutdown timeout, forcing stop")
			grpcServer.Stop()
		}

		stopScanner()

		select {
		case <-scannerDone:
		case <-ctx.Done():
			logger.Error("scanner shutdown timeout", "error", ctx.Err())
		}

		worker.SetShutdownContext(ctx)
		stopWorker()

		select {
		case <-workerDone:
		case <-ctx.Done():
			logger.Error("worker shutdown timeout", "error", ctx.Err())
		}

		stopConsumer()

		select {
		case <-consumerDone:
		case <-ctx.Done():
			logger.Error("Kafka consumer shutdown timeout", "error", ctx.Err())
		}

		if err := commandConsumer.Close(); err != nil {
			logger.Error("failed to close Kafka consumer", "error", err)
		}

		if err := dlqProducer.Close(); err != nil {
			logger.Error("failed to close DLQ producer", "error", err)
		}

		pushClient.Close()

		if err := eventProducer.Close(); err != nil {
			logger.Error("failed to close Kafka producer", "error", err)
		}

		poolClosed := make(chan struct{})

		go func() {
			pool.Close()
			close(poolClosed)
		}()

		select {
		case <-poolClosed:
		case <-ctx.Done():
			logger.Error("database pool close timeout", "error", ctx.Err())
		}
	})
}

func waitForShutdown(timeout time.Duration, shutdown func(context.Context)) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigs)

	<-sigs

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	shutdown(ctx)
}
