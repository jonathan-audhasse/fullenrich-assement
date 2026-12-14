package enrichment

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"fullenrich-light/internal/waterfall"
)

// errNotStarted is the error shown to the client when the enrichment could not be sent to a worker.
const errNotStarted = "could not start the enrichment"

type implService struct {
	Repository Repository
	Publisher  Publisher
}

func Init(repo Repository, pub Publisher) (Service, error) {
	return &implService{Repository: repo, Publisher: pub}, nil
}

// Create validates the request, saves a PENDING enrichment and sends its ID to the
// first provider of the waterfall that can find one of the asked fields. See Service.Create.
func (impl *implService) Create(ctx context.Context, req CreateEnrichmentRequest) (Enrichment, error) {
	slog.Debug("creating new enrichment...", "fields", req.Fields)

	if err := req.Validate(); err != nil {
		return Enrichment{}, err
	}
	e := req.toEnrichment()

	// Found before the insert: an enrichment no provider can handle is never saved.
	first, ok := waterfall.First(e.Missing())

	if !ok {
		return Enrichment{}, fmt.Errorf("no provider can find %v", e.Fields)
	}
	slog.Debug("a provider has been found", "provider", first)

	if err := impl.Repository.Insert(ctx, e); err != nil {
		return Enrichment{}, err
	}
	if err := impl.Publisher.Publish(waterfall.Subject(first), []byte(e.ID.String())); err != nil {
		return Enrichment{}, impl.failToStart(ctx, e, err)
	}

	slog.Debug("enrichment created successfully", "id", e.ID)

	return e, nil
}

// failToStart marks the saved enrichment as FAILED, so it does not stay PENDING forever.
// It returns the publish error, joined with the update error if the update fails too.
// An outbox would make insert + publish atomic and remove this path.
func (impl *implService) failToStart(ctx context.Context, e Enrichment, cause error) error {
	e.Fail(errNotStarted)
	return errors.Join(fmt.Errorf("publish enrichment %s: %w", e.ID, cause), impl.Repository.Update(ctx, e))
}

// List returns one page of enrichments, newest first. See Service.List.
func (impl *implService) List(ctx context.Context, req ListEnrichmentsRequest) ([]Enrichment, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	req.Limit = req.pageSize()

	slog.Debug("listing enrichments", "limit", req.Limit, "offset", req.Offset)

	return impl.Repository.List(ctx, req)
}

// Get returns one enrichment. See Service.Get.
func (impl *implService) Get(ctx context.Context, id uuid.UUID) (Enrichment, error) {
	return impl.Repository.Get(ctx, id)
}

// Delete removes one enrichment. See Service.Delete.
func (impl *implService) Delete(ctx context.Context, id uuid.UUID) error {
	return impl.Repository.Delete(ctx, id)
}
