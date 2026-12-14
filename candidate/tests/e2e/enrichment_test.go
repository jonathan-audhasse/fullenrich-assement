//go:build e2e

package e2e_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	enrichmentpb "fullenrich-light/gen/enrichment"
)

// TestEnrichmentLifecycle creates an enrichment, waits for the workers to finish it,
// finds it with Get and List, deletes it, then checks it is gone.
func TestEnrichmentLifecycle(t *testing.T) {
	ctx := context.Background()

	// Create
	created, err := client.CreateEnrichment(ctx, &enrichmentpb.CreateEnrichmentRequest{
		FirstName: "Ada",
		LastName:  "Lovelace",
		Domain:    "example.com",
		Fields:    []enrichmentpb.Field{enrichmentpb.Field_FIELD_EMAIL, enrichmentpb.Field_FIELD_PHONE, enrichmentpb.Field_FIELD_GAMERTAG},
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.GetId())
	assert.Equal(t, enrichmentpb.Status_STATUS_PENDING, created.GetStatus())

	// Get: the workers end the waterfall with DONE, or FAILED when a provider has no credit left.
	var final enrichmentpb.Status
	require.Eventually(t, func() bool {
		got, err := client.GetEnrichment(ctx, &enrichmentpb.GetEnrichmentRequest{Id: created.GetId()})
		require.NoError(t, err)
		final = got.GetStatus()
		return final == enrichmentpb.Status_STATUS_DONE || final == enrichmentpb.Status_STATUS_FAILED
	}, waitTimeout, waitTick)

	// List: the newest enrichment is on the first page, without filter and with its final status.
	ids, err := listIDs(ctx, &enrichmentpb.ListEnrichmentsRequest{})
	require.NoError(t, err)
	assert.Contains(t, ids, created.GetId())
	ids, err = listIDs(ctx, &enrichmentpb.ListEnrichmentsRequest{Status: final.Enum()})
	require.NoError(t, err)
	assert.Contains(t, ids, created.GetId())
	ids, err = listIDs(ctx, &enrichmentpb.ListEnrichmentsRequest{Status: enrichmentpb.Status_STATUS_PENDING.Enum()})
	require.NoError(t, err)
	assert.NotContains(t, ids, created.GetId())

	// Delete, then Get and Delete again answer NotFound.
	_, err = client.DeleteEnrichment(ctx, &enrichmentpb.DeleteEnrichmentRequest{Id: created.GetId()})
	require.NoError(t, err)
	_, err = client.GetEnrichment(ctx, &enrichmentpb.GetEnrichmentRequest{Id: created.GetId()})
	assert.Equal(t, codes.NotFound, status.Code(err))
	_, err = client.DeleteEnrichment(ctx, &enrichmentpb.DeleteEnrichmentRequest{Id: created.GetId()})
	assert.Equal(t, codes.NotFound, status.Code(err))
}

// TestEnrichmentInvalidInput checks that the API answers InvalidArgument to invalid requests.
func TestEnrichmentInvalidInput(t *testing.T) {
	ctx := context.Background()

	_, err := client.CreateEnrichment(ctx, &enrichmentpb.CreateEnrichmentRequest{FirstName: "Ada"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err), "create without last name, domain and fields")

	_, err = client.GetEnrichment(ctx, &enrichmentpb.GetEnrichmentRequest{Id: "not-a-uuid"})
	assert.Equal(t, codes.InvalidArgument, status.Code(err), "get with an invalid id")

	_, err = listIDs(ctx, &enrichmentpb.ListEnrichmentsRequest{Offset: -1})
	assert.Equal(t, codes.InvalidArgument, status.Code(err), "list with a negative offset")

	_, err = listIDs(ctx, &enrichmentpb.ListEnrichmentsRequest{Status: enrichmentpb.Status_STATUS_UNSPECIFIED.Enum()})
	assert.Equal(t, codes.InvalidArgument, status.Code(err), "list with an unspecified status")
}
