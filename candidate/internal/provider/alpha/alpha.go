// Package alpha is a fake provider that finds emails only.
package alpha

import (
	"context"
	"strings"

	"github.com/brianvoe/gofakeit/v6"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
	"fullenrich-light/internal/provider"
)

const emailHitRate = 0.6

type Alpha struct {
	faker   *gofakeit.Faker
	credits provider.Credits
}

// New returns the provider. Use gofakeit.New(seed) with a fixed seed in tests.
func New(faker *gofakeit.Faker, credits provider.Credits) *Alpha {
	return &Alpha{faker: faker, credits: credits}
}

func (a *Alpha) Name() string { return "alpha" }

func (a *Alpha) Enrich(ctx context.Context, e enrichment.Enrichment) (provider.Result, error) {
	r := provider.Result{}
	if a.faker.Float64Range(0, 1) < emailHitRate {
		r[field.Email] = email(e)
	}
	return provider.Bill(ctx, a.credits, a.Name(), r)
}

// email builds the "first.last@domain" format.
func email(e enrichment.Enrichment) string {
	return strings.ToLower(e.FirstName + "." + e.LastName + "@" + e.Domain)
}
