package enrichment_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// TestEnrichmentFail checks that Fail sets the FAILED status and the reason.
func TestEnrichmentFail(t *testing.T) {
	e := enrichment.Enrichment{Status: enrichment.StatusProcessing}

	e.Fail("provider down")

	assert.Equal(t, enrichment.StatusFailed, e.Status)
	assert.Equal(t, "provider down", e.Error)
}

// TestStatusValid checks that only the known statuses are valid.
func TestStatusValid(t *testing.T) {
	for _, s := range []enrichment.Status{enrichment.StatusPending, enrichment.StatusProcessing, enrichment.StatusDone, enrichment.StatusFailed} {
		assert.True(t, s.Valid(), s)
	}
	for _, s := range []enrichment.Status{"", "UNKNOWN", "done"} {
		assert.False(t, s.Valid(), s)
	}
}

// TestEnrichmentGamertag checks that the gamertag is set, read and no longer missing once found.
func TestEnrichmentGamertag(t *testing.T) {
	e := enrichment.Enrichment{Fields: []field.Field{field.Email, field.Gamertag}}
	assert.Equal(t, []field.Field{field.Email, field.Gamertag}, e.Missing())

	e.Set(field.Gamertag, "ShadowFox42")

	assert.Equal(t, "ShadowFox42", e.Value(field.Gamertag))
	assert.Equal(t, []field.Field{field.Email}, e.Missing())
}
