package enrichment_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// TestCreateEnrichmentRequestValidate checks which create requests are rejected as invalid input.
func TestCreateEnrichmentRequestValidate(t *testing.T) {
	valid := enrichment.CreateEnrichmentRequest{
		FirstName: "Ada",
		LastName:  "Lovelace",
		Domain:    "example.com",
		Fields:    []field.Field{field.Email, field.Phone},
	}
	// with returns a copy of valid changed by edit.
	with := func(edit func(r *enrichment.CreateEnrichmentRequest)) enrichment.CreateEnrichmentRequest {
		r := valid
		edit(&r)
		return r
	}

	testCases := []struct {
		name   string
		req    enrichment.CreateEnrichmentRequest
		expErr error
	}{
		{name: "valid", req: valid},
		{name: "gamertag is a valid field", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.Fields = []field.Field{field.Gamertag} })},
		{name: "empty first name", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.FirstName = "" }), expErr: enrichment.ErrInvalidInput},
		{name: "blank first name", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.FirstName = "  " }), expErr: enrichment.ErrInvalidInput},
		{name: "blank last name", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.LastName = " " }), expErr: enrichment.ErrInvalidInput},
		{name: "blank domain", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.Domain = "" }), expErr: enrichment.ErrInvalidInput},
		{name: "no field", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.Fields = nil }), expErr: enrichment.ErrInvalidInput},
		{name: "unknown field", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.Fields = []field.Field{""} }), expErr: enrichment.ErrInvalidInput},
		{name: "field asked twice", req: with(func(r *enrichment.CreateEnrichmentRequest) { r.Fields = []field.Field{field.Email, field.Email} }), expErr: enrichment.ErrInvalidInput},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.req.Validate(), tc.expErr)
		})
	}
}

// TestListEnrichmentsRequestValidate checks which list requests are rejected as invalid input.
func TestListEnrichmentsRequestValidate(t *testing.T) {
	done, unknown := enrichment.StatusDone, enrichment.Status("UNKNOWN")

	testCases := []struct {
		name   string
		req    enrichment.ListEnrichmentsRequest
		expErr error
	}{
		{name: "zero values", req: enrichment.ListEnrichmentsRequest{}},
		{name: "positive offset", req: enrichment.ListEnrichmentsRequest{Limit: 10, Offset: 20}},
		{name: "negative limit is not an error", req: enrichment.ListEnrichmentsRequest{Limit: -1}},
		{name: "negative offset", req: enrichment.ListEnrichmentsRequest{Offset: -1}, expErr: enrichment.ErrInvalidInput},
		{name: "known status", req: enrichment.ListEnrichmentsRequest{Status: &done}},
		{name: "unknown status", req: enrichment.ListEnrichmentsRequest{Status: &unknown}, expErr: enrichment.ErrInvalidInput},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.req.Validate(), tc.expErr)
		})
	}
}
