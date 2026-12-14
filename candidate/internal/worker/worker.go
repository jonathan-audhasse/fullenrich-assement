// Package worker runs one step of the waterfall: it calls one provider for one enrichment.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/provider"
	"fullenrich-light/internal/waterfall"
)

type Store interface {
	Get(ctx context.Context, id uuid.UUID) (enrichment.Enrichment, error)
	Update(ctx context.Context, e enrichment.Enrichment) error
}

type Publisher interface {
	Publish(subject string, data []byte) error
}

type Worker struct {
	provider provider.Provider
	store    Store
	pub      Publisher
	log      *slog.Logger
}

func New(p provider.Provider, store Store, pub Publisher, log *slog.Logger) *Worker {
	return &Worker{provider: p, store: store, pub: pub, log: log.With("provider", p.Name())}
}

// Handle calls the provider for the enrichment, saves the result,
// then sends the enrichment to the next provider if data is still missing.
func (w *Worker) Handle(ctx context.Context, id uuid.UUID) error {
	e, err := w.store.Get(ctx, id)
	if errors.Is(err, enrichment.ErrNotFound) {
		w.log.Warn("enrichment deleted, skip", "id", id)
		return nil
	}
	if err != nil {
		return err
	}

	result, err := w.provider.Enrich(ctx, e)
	if err != nil {
		return w.fail(ctx, e, err)
	}

	apply(&e, result)

	// Go to the next provider that can find a missing field. Nothing missing or
	// no such provider: the enrichment is done.
	next, hasNext := waterfall.Next(w.provider.Name(), e.Missing())
	if !hasNext {
		e.Status = enrichment.StatusDone
		w.log.Info("enrichment done", "id", id)
		return w.store.Update(ctx, e)
	}

	e.Status = enrichment.StatusProcessing
	if err := w.store.Update(ctx, e); err != nil {
		return err
	}
	return w.pub.Publish(waterfall.Subject(next), []byte(e.ID.String()))
}

func (w *Worker) fail(ctx context.Context, e enrichment.Enrichment, cause error) error {
	w.log.Error("enrichment failed", "id", e.ID, "error", cause)
	e.Status = enrichment.StatusFailed
	e.Error = fmt.Sprintf("provider %s: %v", w.provider.Name(), cause)
	return w.store.Update(ctx, e)
}

// apply fills the missing asked fields only. Data already found and fields
// not asked by the client are not changed.
func apply(e *enrichment.Enrichment, r provider.Result) {
	for _, f := range e.Missing() {
		if v := r[f]; v != "" {
			e.Set(f, v)
		}
	}
}
