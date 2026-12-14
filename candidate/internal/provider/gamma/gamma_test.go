package gamma_test

import (
	"context"
	"testing"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fullenrich-light/gen/mocks/provider"
	"fullenrich-light/internal/credit"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
	"fullenrich-light/internal/provider/gamma"
)

// TestGammaEnrich checks over many calls that gamma only finds gamertags, finds some but not all,
// and consumes one credit exactly when it finds one.
func TestGammaEnrich(t *testing.T) {
	const calls = 100
	ctx := context.Background()
	consumed := 0
	credits := mocks.NewMockCredits(t)
	credits.EXPECT().Consume(ctx, "gamma").RunAndReturn(func(context.Context, string) error {
		consumed++
		return nil
	})
	g := gamma.New(gofakeit.New(42), credits)

	found := 0
	for range calls {
		res, err := g.Enrich(ctx, enrichment.Enrichment{Fields: []field.Field{field.Gamertag}})
		require.NoError(t, err)
		if res[field.Gamertag] != "" {
			found++
		}
		delete(res, field.Gamertag)
		require.Empty(t, res, "gamma returns gamertags only")
	}

	assert.Equal(t, found, consumed, "one credit per gamertag found")
	assert.Greater(t, found, 0)
	assert.Less(t, found, calls)
}

// TestGammaEnrichNoCredit checks that an empty credit pool is returned as an error when a gamertag is found.
func TestGammaEnrichNoCredit(t *testing.T) {
	ctx := context.Background()
	credits := mocks.NewMockCredits(t)
	credits.EXPECT().Consume(ctx, "gamma").Return(credit.ErrInsufficientCredits).Maybe()
	g := gamma.New(gofakeit.New(42), credits)

	var err error
	for range 20 {
		if _, err = g.Enrich(ctx, enrichment.Enrichment{}); err != nil {
			break
		}
	}

	assert.ErrorIs(t, err, credit.ErrInsufficientCredits)
}
