// Command worker runs one NATS worker per provider of the waterfall.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"

	"fullenrich-light/internal/config"
	"fullenrich-light/internal/credit"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/provider"
	"fullenrich-light/internal/provider/alpha"
	"fullenrich-light/internal/provider/beta"
	"fullenrich-light/internal/provider/gamma"
	"fullenrich-light/internal/waterfall"
	"fullenrich-light/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()
	log := slog.Default()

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

	credits := credit.NewPostgresRepository(db)

	// Each provider has its own faker: a gofakeit.Faker is not safe for concurrent use.
	providers := map[string]provider.Provider{
		"alpha": alpha.New(gofakeit.New(0), credits),
		"beta":  beta.New(gofakeit.New(0), credits),
		"gamma": gamma.New(gofakeit.New(0), credits),
	}

	store := enrichment.InitPostgresRepository(db)

	for _, step := range waterfall.Steps {
		name := step.Provider
		p, ok := providers[name]
		if !ok {
			return fmt.Errorf("provider %q is in the waterfall but not registered", name)
		}
		w := worker.New(p, store, nc, log)

		// Queue group: when several workers run, each message goes to only one of them.
		_, err := nc.QueueSubscribe(waterfall.Subject(name), name, func(msg *nats.Msg) {
			id, err := uuid.Parse(string(msg.Data))
			if err != nil {
				log.Error("invalid message", "provider", name, "data", string(msg.Data))
				return
			}
			if err := w.Handle(ctx, id); err != nil {
				log.Error("handle enrichment", "provider", name, "id", id, "error", err)
			}
		})
		if err != nil {
			return err
		}
		log.Info("worker started", "provider", name, "subject", waterfall.Subject(name))
	}

	<-ctx.Done()
	return nc.Drain()
}
