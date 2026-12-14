package enrichment

import (
	"context"

	"github.com/google/uuid"
)

// Repository stores enrichments. InitPostgresRepository returns the Postgres implementation.
// You can add the methods you need.
type Repository interface {
	Insert(ctx context.Context, e Enrichment) error
	// Get returns ErrNotFound when the enrichment does not exist.
	Get(ctx context.Context, id uuid.UUID) (Enrichment, error)
	// Update saves the data found by the providers and the status.
	Update(ctx context.Context, e Enrichment) error
	// Delete returns ErrNotFound when the enrichment does not exist.
	Delete(ctx context.Context, id uuid.UUID) error
	// List returns one page of enrichments ordered by creation date, newest first.
	// req is expected to be valid and normalized by the service.
	List(ctx context.Context, req ListEnrichmentsRequest) ([]Enrichment, error)
}
