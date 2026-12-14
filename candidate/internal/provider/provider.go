// Package provider defines what a data provider is.
// Each provider runs in its own worker and is called through NATS.
package provider

import (
	"context"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// Result is the data a provider found, by field. A missing key means "not found".
type Result map[field.Field]string

// Credits is the pool of credits of each provider.
type Credits interface {
	Consume(ctx context.Context, provider string) error
}

type Provider interface {
	Name() string
	// Enrich returns the data found.
	Enrich(ctx context.Context, e enrichment.Enrichment) (Result, error)
}

// Bill consumes one credit of the provider when r has data.
func Bill(ctx context.Context, credits Credits, provider string, r Result) (Result, error) {
	if len(r) == 0 {
		return r, nil
	}
	if err := credits.Consume(ctx, provider); err != nil {
		return nil, err
	}
	return r, nil
}
