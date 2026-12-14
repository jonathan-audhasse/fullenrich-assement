// Package beta is a fake provider that finds emails and phones.
package beta

import (
	"context"
	"strings"

	"github.com/brianvoe/gofakeit/v6"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
	"fullenrich-light/internal/provider"
)

const (
	emailHitRate = 0.4
	phoneHitRate = 0.5
)

type Beta struct {
	faker   *gofakeit.Faker
	credits provider.Credits
}

// New returns the provider. Use gofakeit.New(seed) with a fixed seed in tests.
func New(faker *gofakeit.Faker, credits provider.Credits) *Beta {
	return &Beta{faker: faker, credits: credits}
}

func (b *Beta) Name() string { return "beta" }

// Params are the parameters of a call to the beta API.
type Params struct {
	FindEmail bool `json:"find_email"`
	FindPhone bool `json:"find_phone"`
}

// DefaultParams asks for every field beta can find.
func DefaultParams() Params {
	return Params{FindEmail: true, FindPhone: true}
}

func (b *Beta) Enrich(ctx context.Context, e enrichment.Enrichment) (provider.Result, error) {
	return provider.Bill(ctx, b.credits, b.Name(), b.search(e, DefaultParams()))
}

// search is the fake call to the beta API. It looks only for the fields set in p.
func (b *Beta) search(e enrichment.Enrichment, p Params) provider.Result {
	r := provider.Result{}
	if p.FindEmail && b.faker.Float64Range(0, 1) < emailHitRate {
		r[field.Email] = email(e)
	}
	if p.FindPhone && b.faker.Float64Range(0, 1) < phoneHitRate {
		r[field.Phone] = b.faker.PhoneFormatted()
	}
	return r
}

// email builds the "flast@domain" format: first letter of the first name + last name.
func email(e enrichment.Enrichment) string {
	initial := ""
	if e.FirstName != "" {
		initial = string([]rune(e.FirstName)[0])
	}
	return strings.ToLower(initial + e.LastName + "@" + e.Domain)
}
