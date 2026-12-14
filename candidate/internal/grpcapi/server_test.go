package grpcapi

import (
	"context"
	"testing"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	enrichmentpb "fullenrich-light/gen/enrichment"
	enrichmentmocks "fullenrich-light/gen/mocks/enrichment"
	grpcmocks "fullenrich-light/gen/mocks/grpc"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// TestServerListEnrichments checks that the request reaches the service, that each
// enrichment is streamed in order, and that errors are mapped to gRPC codes.
func TestServerListEnrichments(t *testing.T) {
	ctx := context.Background()
	req := &enrichmentpb.ListEnrichmentsRequest{Limit: 10, Offset: 20, Status: enrichmentpb.Status_STATUS_DONE.Enum()}
	mockEnrichments := make([]enrichment.Enrichment, 2)
	require.NoError(t, gofakeit.Struct(&mockEnrichments[0]))
	require.NoError(t, gofakeit.Struct(&mockEnrichments[1]))
	mockErr := gofakeit.Error()

	testCases := []struct {
		name string
		// list is the service behavior.
		list func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error)
		// sendErr is returned by the stream on each Send.
		sendErr error
		expCode codes.Code
		// expSent are the ids sent on the stream, in order. Empty: Send must not be called.
		expSent []string
	}{
		{
			name: "invalid input is InvalidArgument",
			list: func(*testing.T, enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				return nil, enrichment.ErrInvalidInput
			},
			expCode: codes.InvalidArgument,
		},
		{
			name: "service error is Internal",
			list: func(*testing.T, enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				return nil, mockErr
			},
			expCode: codes.Internal,
		},
		{
			name: "no enrichment sends nothing",
			list: func(*testing.T, enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				return nil, nil
			},
			expCode: codes.OK,
		},
		{
			name: "each enrichment is sent in order",
			list: func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				done := enrichment.StatusDone
				require.Equal(t, enrichment.ListEnrichmentsRequest{Limit: 10, Offset: 20, Status: &done}, req)
				return mockEnrichments, nil
			},
			expCode: codes.OK,
			expSent: []string{mockEnrichments[0].ID.String(), mockEnrichments[1].ID.String()},
		},
		{
			name: "send error stops the stream",
			list: func(*testing.T, enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				return mockEnrichments, nil
			},
			sendErr: status.Error(codes.Canceled, "client gone"),
			expCode: codes.Canceled,
			expSent: []string{mockEnrichments[0].ID.String()},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			svc := enrichmentmocks.NewMockService(t)
			svc.EXPECT().List(ctx, mock.Anything).RunAndReturn(
				func(_ context.Context, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
					return tc.list(t, req)
				})
			stream := grpcmocks.NewMockServerStreamingServer[enrichmentpb.Enrichment](t)
			stream.EXPECT().Context().Return(ctx)
			var sent []string
			if len(tc.expSent) > 0 {
				stream.EXPECT().Send(mock.Anything).RunAndReturn(func(e *enrichmentpb.Enrichment) error {
					sent = append(sent, e.GetId())
					return tc.sendErr
				})
			}

			// call server
			err := NewServer(svc).ListEnrichments(req, stream)

			require.Equal(t, tc.expCode, status.Code(err))
			assert.Equal(t, tc.expSent, sent)
		})
	}
}

// TestServerCreateEnrichment checks that the request reaches the service, and that
// errors are mapped to gRPC codes.
func TestServerCreateEnrichment(t *testing.T) {
	ctx := context.Background()
	req := &enrichmentpb.CreateEnrichmentRequest{
		FirstName: "Ada",
		LastName:  "Lovelace",
		Domain:    "example.com",
		Fields:    []enrichmentpb.Field{enrichmentpb.Field_FIELD_EMAIL, enrichmentpb.Field_FIELD_PHONE},
	}
	var mockEnrichment enrichment.Enrichment
	require.NoError(t, gofakeit.Struct(&mockEnrichment))
	mockErr := gofakeit.Error()

	testCases := []struct {
		name string
		// create is the service behavior.
		create  func(t *testing.T, req enrichment.CreateEnrichmentRequest) (enrichment.Enrichment, error)
		expCode codes.Code
	}{
		{
			name: "invalid input is InvalidArgument",
			create: func(*testing.T, enrichment.CreateEnrichmentRequest) (enrichment.Enrichment, error) {
				return enrichment.Enrichment{}, enrichment.ErrInvalidInput
			},
			expCode: codes.InvalidArgument,
		},
		{
			name: "service error is Internal",
			create: func(*testing.T, enrichment.CreateEnrichmentRequest) (enrichment.Enrichment, error) {
				return enrichment.Enrichment{}, mockErr
			},
			expCode: codes.Internal,
		},
		{
			name: "created enrichment is returned",
			create: func(t *testing.T, got enrichment.CreateEnrichmentRequest) (enrichment.Enrichment, error) {
				require.Equal(t, enrichment.CreateEnrichmentRequest{
					FirstName: "Ada",
					LastName:  "Lovelace",
					Domain:    "example.com",
					Fields:    []field.Field{field.Email, field.Phone},
				}, got)
				return mockEnrichment, nil
			},
			expCode: codes.OK,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			svc := enrichmentmocks.NewMockService(t)
			svc.EXPECT().Create(ctx, mock.Anything).RunAndReturn(
				func(_ context.Context, req enrichment.CreateEnrichmentRequest) (enrichment.Enrichment, error) {
					return tc.create(t, req)
				})

			// call server
			res, err := NewServer(svc).CreateEnrichment(ctx, req)

			require.Equal(t, tc.expCode, status.Code(err))
			if tc.expCode != codes.OK {
				return
			}

			assert.Equal(t, mockEnrichment.ID.String(), res.GetId())
		})
	}
}

// TestServerGetEnrichment checks the id validation, that the parsed id reaches the service,
// and that errors are mapped to gRPC codes.
func TestServerGetEnrichment(t *testing.T) {
	ctx := context.Background()
	var mockEnrichment enrichment.Enrichment
	require.NoError(t, gofakeit.Struct(&mockEnrichment))
	mockErr := gofakeit.Error()

	testCases := []struct {
		name string
		id   string
		// get is the service behavior. nil: the service must not be called.
		get     func(t *testing.T, id uuid.UUID) (enrichment.Enrichment, error)
		expCode codes.Code
	}{
		{
			name:    "invalid id is InvalidArgument",
			id:      "not-a-uuid",
			expCode: codes.InvalidArgument,
		},
		{
			name: "not found is NotFound",
			id:   mockEnrichment.ID.String(),
			get: func(*testing.T, uuid.UUID) (enrichment.Enrichment, error) {
				return enrichment.Enrichment{}, enrichment.ErrNotFound
			},
			expCode: codes.NotFound,
		},
		{
			name: "service error is Internal",
			id:   mockEnrichment.ID.String(),
			get: func(*testing.T, uuid.UUID) (enrichment.Enrichment, error) {
				return enrichment.Enrichment{}, mockErr
			},
			expCode: codes.Internal,
		},
		{
			name: "found enrichment is returned",
			id:   mockEnrichment.ID.String(),
			get: func(t *testing.T, id uuid.UUID) (enrichment.Enrichment, error) {
				require.Equal(t, mockEnrichment.ID, id)
				return mockEnrichment, nil
			},
			expCode: codes.OK,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			svc := enrichmentmocks.NewMockService(t)
			if tc.get != nil {
				svc.EXPECT().Get(ctx, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID) (enrichment.Enrichment, error) {
					return tc.get(t, id)
				})
			}

			// call server
			res, err := NewServer(svc).GetEnrichment(ctx, &enrichmentpb.GetEnrichmentRequest{Id: tc.id})

			require.Equal(t, tc.expCode, status.Code(err))
			if tc.expCode != codes.OK {
				return
			}

			assert.Equal(t, tc.id, res.GetId())
		})
	}
}

// TestServerDeleteEnrichment checks the id validation, that the parsed id reaches the service,
// and that errors are mapped to gRPC codes.
func TestServerDeleteEnrichment(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	mockErr := gofakeit.Error()

	testCases := []struct {
		name string
		id   string
		// delete is the service behavior. nil: the service must not be called.
		delete  func(t *testing.T, id uuid.UUID) error
		expCode codes.Code
	}{
		{
			name:    "invalid id is InvalidArgument",
			id:      "not-a-uuid",
			expCode: codes.InvalidArgument,
		},
		{
			name:    "not found is NotFound",
			id:      id.String(),
			delete:  func(*testing.T, uuid.UUID) error { return enrichment.ErrNotFound },
			expCode: codes.NotFound,
		},
		{
			name:    "service error is Internal",
			id:      id.String(),
			delete:  func(*testing.T, uuid.UUID) error { return mockErr },
			expCode: codes.Internal,
		},
		{
			name: "enrichment is deleted",
			id:   id.String(),
			delete: func(t *testing.T, got uuid.UUID) error {
				require.Equal(t, id, got)
				return nil
			},
			expCode: codes.OK,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			svc := enrichmentmocks.NewMockService(t)
			if tc.delete != nil {
				svc.EXPECT().Delete(ctx, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID) error {
					return tc.delete(t, id)
				})
			}

			// call server
			res, err := NewServer(svc).DeleteEnrichment(ctx, &enrichmentpb.DeleteEnrichmentRequest{Id: tc.id})

			require.Equal(t, tc.expCode, status.Code(err))
			if tc.expCode != codes.OK {
				return
			}

			assert.NotNil(t, res)
		})
	}
}
