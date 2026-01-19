package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/naruneph/go-micro/api/authv1"
	"github.com/naruneph/go-micro/pkg/events"
	"github.com/naruneph/go-micro/pkg/logger"
	"github.com/naruneph/go-micro/services/auth/internal/config"
	"github.com/naruneph/go-micro/services/auth/internal/handler"
	grpchandler "github.com/naruneph/go-micro/services/auth/internal/handler/grpc"
	"github.com/naruneph/go-micro/services/auth/internal/repository/postgres"
	"github.com/naruneph/go-micro/services/auth/internal/service"

	_ "github.com/jackc/pgx/v5/stdlib"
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

	log := logger.New(logger.Config{
		Level:       cfg.Logger.Level,
		Format:      cfg.Logger.Format,
		Development: cfg.Logger.Development,
	})

	log.Info("starting auth service",
		"http_addr", cfg.Server.Address(),
		"grpc_addr", cfg.GRPC.Address(),
	)

	db, err := connectDB(cfg.Database, log)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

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
		log.Warn("failed to connect to RabbitMQ, events will not be published", "error", err)
	} else {
		defer func() {
			if err := rabbitConn.Close(); err != nil {
				log.Warn("failed to close RabbitMQ connection", "error", err)
			}
		}()
		log.Info("connected to RabbitMQ", "url", cfg.RabbitMQ.URL)

		if err := rabbitConn.SetupTopology(); err != nil {
			log.Warn("failed to setup RabbitMQ topology", "error", err)
		} else {
			log.Info("RabbitMQ topology configured")
		}
	}

	var eventPublisher *events.Publisher
	if rabbitConn != nil {
		eventPublisher = events.NewPublisher(rabbitConn)
		log.Info("event publisher initialized")
	}

	userRepo := postgres.NewUserRepository(db)

	userService := service.NewUserService(userRepo, log, eventPublisher)

	userHandler := handler.NewUserHandler(userService, log)

	router := handler.NewRouter(userHandler)

	httpServer := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	grpcServer := grpc.NewServer()
	authServer := grpchandler.NewAuthServer(userService, log)
	authv1.RegisterAuthServiceServer(grpcServer, authServer)
	reflection.Register(grpcServer) // Enable reflection for debugging

	lc := net.ListenConfig{}
	grpcListener, err := lc.Listen(context.Background(), "tcp", cfg.GRPC.Address())
	if err != nil {
		return fmt.Errorf("failed to listen for gRPC: %w", err)
	}

	serverErrors := make(chan error, 2)

	go func() {
		log.Info("gRPC server listening", "addr", cfg.GRPC.Address())
		serverErrors <- grpcServer.Serve(grpcListener)
	}()

	go func() {
		log.Info("HTTP server listening", "addr", cfg.Server.Address())
		serverErrors <- httpServer.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)

	case sig := <-shutdown:
		log.Info("shutdown signal received", "signal", sig)

		grpcServer.GracefulStop()

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			httpServer.Close()
			return fmt.Errorf("failed to gracefully shutdown HTTP: %w", err)
		}
	}

	log.Info("servers stopped")
	return nil
}

func connectDB(cfg config.DatabaseConfig, log *logger.Logger) (*sql.DB, error) {
	const maxRetries = 10
	const retryDelay = 2 * time.Second

	var db *sql.DB
	var err error

	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("pgx", cfg.DSN())
		if err != nil {
			log.Warn("failed to open database connection", "attempt", i+1, "error", err)
			time.Sleep(retryDelay)
			continue
		}

		db.SetMaxOpenConns(cfg.MaxOpenConns)
		db.SetMaxIdleConns(cfg.MaxIdleConns)
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = db.PingContext(ctx)
		cancel()

		if err != nil {
			log.Warn("failed to ping database", "attempt", i+1, "error", err)
			db.Close()
			time.Sleep(retryDelay)
			continue
		}

		log.Info("connected to database")
		return db, nil
	}

	return nil, fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
}
