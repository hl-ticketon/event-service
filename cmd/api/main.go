package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hl-ticketon/common/connections"
	eventpb "github.com/hl-ticketon/common/proto/event"
	locationpb "github.com/hl-ticketon/common/proto/location"
	"github.com/hl-ticketon/common/rpc"

	"github.com/hl-ticketon/event-service/internal/application/event"
	"github.com/hl-ticketon/event-service/internal/application/location"
	"github.com/hl-ticketon/event-service/internal/config"
	"github.com/hl-ticketon/event-service/internal/infrastructure/db/postgres"
	"github.com/hl-ticketon/event-service/internal/interfaces/grpc"
)

func main() {
	// Config
	cfg := config.Inst()

	// Logger
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true}))
	ctx := context.Background()

	// Connections (DB, Cache, Message Broker, etc.)
	// Postgres
	postgresClient, err := connections.NewPostgresClient(ctx, cfg.DB.URL, log)
	if err != nil {
		log.Error("error occurred while preparing postgres database connection", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer postgresClient.Close()

	// Repositories
	locationRepository := postgres.NewLocationRepository(postgresClient)
	eventRepository := postgres.NewEventRepository(postgresClient, locationRepository)

	// RPC Clients
	userServiceRPC, err := rpc.NewUserServiceClient(cfg.RPC.UserServiceURL)
	organizationServiceRPC, err := rpc.NewOrganizationServiceClient(cfg.RPC.OrganizationServiceURL)

	// Services
	locationService := location.NewService(log, locationRepository, userServiceRPC, organizationServiceRPC)
	eventService := event.NewService(log, eventRepository, userServiceRPC, organizationServiceRPC)

	// Interfaces (GRPC, HTTP, etc.)
	locationServer := grpc.NewLocationServer(locationService)
	eventServer := grpc.NewEventServer(eventService)

	// gRPC Server
	grpcServer, err := grpc.NewServer(cfg.GRPC.Port, log)
	if err != nil {
		log.Error("failed to create gRPC server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	locationpb.RegisterLocationServiceServer(grpcServer.Srv, locationServer)
	eventpb.RegisterEventServiceServer(grpcServer.Srv, eventServer)

	go grpcServer.Start()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	done := make(chan bool, 1)
	go func() {
		grpcServer.Stop()
		done <- true
	}()

	select {
	case <-ctx.Done():
		log.Error("Server shutdown timed out")
		os.Exit(1)
	case <-done:
		log.Info("Server gracefully stopped")
		os.Exit(0)
	}
}
