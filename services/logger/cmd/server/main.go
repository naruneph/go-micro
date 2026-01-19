package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/naruneph/go-micro/services/logger/internal/config"
	"github.com/naruneph/go-micro/services/logger/internal/consumer"
	"github.com/naruneph/go-micro/services/logger/internal/handler"
	mongorepo "github.com/naruneph/go-micro/services/logger/internal/repository/mongo"
	"github.com/naruneph/go-micro/services/logger/internal/service"

	"github.com/naruneph/go-micro/pkg/events"
	applogger "github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/pkg/validator"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}

	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runHealthcheck() int {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := &http.Client{}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("http://localhost:%s/health", port),
		http.NoBody,
	)
	if err != nil {
		return 1
	}

	resp, err := client.Do(req)
	if err != nil {
		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	log := applogger.New(applogger.Config{
		Level:       cfg.Logger.Level,
		Format:      cfg.Logger.Format,
		Development: cfg.Logger.Development,
	})

	ctx := context.Background()
	mongoClient, err := mongorepo.Connect(ctx, cfg.Database.URI)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	defer mongoClient.Disconnect(ctx)

	log.Info("connected to MongoDB", "uri", cfg.Database.URI)

	rabbitConn, err := events.NewConnection(events.ConnectionConfig{
		URL:        cfg.RabbitMQ.URL,
		MaxRetries: 10,
		RetryDelay: 2 * time.Second,
		OnRetry: func(attempt int, err error) {
			log.Warn("failed to connect to RabbitMQ, retrying...",
				"attempt", attempt,
				"error", err,
			)
		},
	})
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}
	defer func() { _ = rabbitConn.Close() }()

	log.Info("connected to RabbitMQ", "url", cfg.RabbitMQ.URL)

	if err := rabbitConn.SetupTopology(); err != nil {
		return fmt.Errorf("failed to setup RabbitMQ topology: %w", err)
	}
	log.Info("RabbitMQ topology configured")

	logRepo := mongorepo.NewLogRepository(mongoClient, cfg.Database.Database, cfg.Database.Collection)
	logService := service.NewLogService(logRepo)
	healthChecker := service.NewHealthChecker(logRepo)

	val := validator.New()
	logHandler := handler.NewLogHandler(logService, log, val)
	healthHandler := handler.NewHealthHandler(healthChecker)

	router := handler.NewRouter(logHandler, healthHandler)

	consumerCtx, consumerCancel := context.WithCancel(context.Background())
	defer consumerCancel()

	eventConsumer := consumer.NewEventConsumer(rabbitConn, logService, log, cfg.RabbitMQ.QueueName)
	if err := eventConsumer.Start(consumerCtx); err != nil {
		return fmt.Errorf("failed to start event consumer: %w", err)
	}
	log.Info("started event consumer", "queue", cfg.RabbitMQ.QueueName)

	srv := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Info("starting logger service", "address", cfg.Server.Address())
		serverErrors <- srv.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		log.Info("shutdown signal received", "signal", sig)

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			srv.Close()
			return fmt.Errorf("failed to gracefully shutdown: %w", err)
		}
	}

	log.Info("server stopped")
	return nil
}
