// Command api runs the gRPC API.
package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/config"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/grpcapi"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()
	if os.Getenv("LOG_LEVEL") == "debug" {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	nc, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		return err
	}
	defer nc.Close()

	svc, err := enrichment.Init(enrichment.InitPostgresRepository(db), nc)
	if err != nil {
		return err
	}

	server := grpc.NewServer()
	enrichmentpb.RegisterEnrichmentServiceServer(server, grpcapi.NewServer(svc))
	reflection.Register(server) // lets grpcurl discover the API

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

	slog.Info("gRPC API listening", "addr", cfg.GRPCAddr)
	return server.Serve(lis)
}
