package grpcapi

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// TestToProtoEnrichment checks that every field of the domain enrichment reaches the gRPC message.
func TestToProtoEnrichment(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	e := enrichment.Enrichment{
		ID:        uuid.New(),
		FirstName: "Ada",
		LastName:  "Lovelace",
		Domain:    "example.com",
		Fields:    []field.Field{field.Email, field.Phone, field.Gamertag},
		Email:     "ada.lovelace@example.com",
		Phone:     "+33 6 00 00 00 00",
		Gamertag:  "ShadowFox42",
		Status:    enrichment.StatusFailed,
		Error:     "provider beta: insufficient credits",
		CreatedAt: created,
		UpdatedAt: created.Add(time.Minute),
	}

	got := toProtoEnrichment(e)

	assert.Equal(t, e.ID.String(), got.GetId())
	assert.Equal(t, "Ada", got.GetFirstName())
	assert.Equal(t, "Lovelace", got.GetLastName())
	assert.Equal(t, "example.com", got.GetDomain())
	assert.Equal(t, []enrichmentpb.Field{enrichmentpb.Field_FIELD_EMAIL, enrichmentpb.Field_FIELD_PHONE, enrichmentpb.Field_FIELD_GAMERTAG}, got.GetFields())
	assert.Equal(t, enrichmentpb.Status_STATUS_FAILED, got.GetStatus())
	assert.Equal(t, e.Error, got.GetError())
	assert.Equal(t, created, got.GetCreatedAt().AsTime())
	assert.Equal(t, created.Add(time.Minute), got.GetUpdatedAt().AsTime())
	assert.Equal(t, e.Email, got.GetEmail())
	assert.Equal(t, e.Phone, got.GetPhone())
	assert.Equal(t, e.Gamertag, got.GetGamertag())
}

// TestToListRequest checks that a status that is not set means no filter, and that
// a status that is not one of the known statuses is rejected by Validate.
func TestToListRequest(t *testing.T) {
	done := enrichment.StatusDone

	testCases := []struct {
		name   string
		req    *enrichmentpb.ListEnrichmentsRequest
		expReq enrichment.ListEnrichmentsRequest
		expErr error
	}{
		{
			name:   "no status means no filter",
			req:    &enrichmentpb.ListEnrichmentsRequest{Limit: 10, Offset: 20},
			expReq: enrichment.ListEnrichmentsRequest{Limit: 10, Offset: 20},
		},
		{
			name:   "known status is kept",
			req:    &enrichmentpb.ListEnrichmentsRequest{Status: enrichmentpb.Status_STATUS_DONE.Enum()},
			expReq: enrichment.ListEnrichmentsRequest{Status: &done},
		},
		{
			name:   "unspecified status is invalid",
			req:    &enrichmentpb.ListEnrichmentsRequest{Status: enrichmentpb.Status_STATUS_UNSPECIFIED.Enum()},
			expErr: enrichment.ErrInvalidInput,
		},
		{
			name:   "unknown status is invalid",
			req:    &enrichmentpb.ListEnrichmentsRequest{Status: enrichmentpb.Status(99).Enum()},
			expErr: enrichment.ErrInvalidInput,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			res := toListRequest(tc.req)

			require.ErrorIs(t, res.Validate(), tc.expErr)
			if tc.expErr != nil {
				return
			}

			assert.Equal(t, tc.expReq, res)
		})
	}
}
