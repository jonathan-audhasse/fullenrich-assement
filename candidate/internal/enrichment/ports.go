package enrichment

import (
	"context"

	"github.com/google/uuid"
)

// Service manages enrichments. Init returns the implementation.
type Service interface {
	// Create validates the request, saves a PENDING enrichment and starts its waterfall.
	// It returns an error that wraps ErrInvalidInput when the request is not valid.
	Create(ctx context.Context, req CreateEnrichmentRequest) (Enrichment, error)
	// List returns one page of enrichments, newest first.
	// It returns an error that wraps ErrInvalidInput when the request is not valid.
	List(ctx context.Context, req ListEnrichmentsRequest) ([]Enrichment, error)
	// Get returns one enrichment. It returns ErrNotFound when it does not exist.
	Get(ctx context.Context, id uuid.UUID) (Enrichment, error)
	// Delete removes one enrichment. It returns ErrNotFound when it does not exist.
	Delete(ctx context.Context, id uuid.UUID) error
}

// Publisher sends a message on a NATS subject. *nats.Conn implements it.
type Publisher interface {
	Publish(subject string, data []byte) error
}
