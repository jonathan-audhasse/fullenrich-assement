// Package gamma is a fake provider that finds gamertags only.
package gamma

import (
	"context"

	"github.com/brianvoe/gofakeit/v6"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
	"fullenrich-light/internal/provider"
)

// gamertagHitRate is low: a gamertag is rarer to find than an email or a phone number.
const gamertagHitRate = 0.3

type Gamma struct {
	faker   *gofakeit.Faker
	credits provider.Credits
}

// New returns the provider. Use gofakeit.New(seed) with a fixed seed in tests.
func New(faker *gofakeit.Faker, credits provider.Credits) *Gamma {
	return &Gamma{faker: faker, credits: credits}
}

func (g *Gamma) Name() string { return "gamma" }

// Enrich finds the gamertag of the person, and bills one credit when it finds it.
func (g *Gamma) Enrich(ctx context.Context, _ enrichment.Enrichment) (provider.Result, error) {
	r := provider.Result{}
	if g.faker.Float64Range(0, 1) < gamertagHitRate {
		r[field.Gamertag] = g.faker.Gamertag()
	}
	return provider.Bill(ctx, g.credits, g.Name(), r)
}
