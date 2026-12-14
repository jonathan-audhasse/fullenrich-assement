package enrichment_test

import (
	"context"
	"testing"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"fullenrich-light/gen/mocks/enrichment"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// TestServiceList checks the input validation, the limit and offset sent to the
// repository, and that the repository result or error is returned as is.
func TestServiceList(t *testing.T) {
	ctx := context.Background()
	mockEnrichments := make([]enrichment.Enrichment, 2)
	require.NoError(t, gofakeit.Struct(&mockEnrichments[0]))
	require.NoError(t, gofakeit.Struct(&mockEnrichments[1]))
	mockErr := gofakeit.Error()
	done, unknown := enrichment.StatusDone, enrichment.Status("UNKNOWN")

	testCases := []struct {
		name          string
		limit, offset int
		status        *enrichment.Status
		// list is the repository behavior. nil: the repository must not be called.
		list   func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error)
		expErr error
		expRes []enrichment.Enrichment
	}{
		{
			name:   "negative offset is invalid",
			limit:  10,
			offset: -1,
			expErr: enrichment.ErrInvalidInput,
		},
		{
			name:  "repository error is returned",
			limit: 10,
			list: func(*testing.T, enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				return nil, mockErr
			},
			expErr: mockErr,
		},
		{
			name:   "limit and offset are kept",
			limit:  10,
			offset: 20,
			list: func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				require.Equal(t, 10, req.Limit)
				require.Equal(t, 20, req.Offset)
				require.Nil(t, req.Status)
				return mockEnrichments, nil
			},
			expRes: mockEnrichments,
		},
		{
			name:   "status is passed to the repository",
			limit:  10,
			status: &done,
			list: func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				require.Equal(t, &done, req.Status)
				return mockEnrichments, nil
			},
			expRes: mockEnrichments,
		},
		{
			name:   "unknown status is invalid",
			limit:  10,
			status: &unknown,
			expErr: enrichment.ErrInvalidInput,
		},
		{
			name:  "zero limit uses the default",
			limit: 0,
			list: func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				require.Equal(t, enrichment.DefaultListLimit, req.Limit)
				return mockEnrichments, nil
			},
			expRes: mockEnrichments,
		},
		{
			name:  "negative limit uses the default",
			limit: -5,
			list: func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				require.Equal(t, enrichment.DefaultListLimit, req.Limit)
				return mockEnrichments, nil
			},
			expRes: mockEnrichments,
		},
		{
			name:  "limit above the maximum is capped",
			limit: 1000,
			list: func(t *testing.T, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
				require.Equal(t, enrichment.MaxListLimit, req.Limit)
				return mockEnrichments, nil
			},
			expRes: mockEnrichments,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			repo := mocks.NewMockRepository(t)
			if tc.list != nil {
				repo.EXPECT().List(ctx, mock.Anything).RunAndReturn(
					func(_ context.Context, req enrichment.ListEnrichmentsRequest) ([]enrichment.Enrichment, error) {
						return tc.list(t, req)
					})
			}
			svc, err := enrichment.Init(repo, mocks.NewMockPublisher(t))
			require.NoError(t, err)

			// call service
			res, err := svc.List(ctx, enrichment.ListEnrichmentsRequest{Limit: tc.limit, Offset: tc.offset, Status: tc.status})
			require.ErrorIs(t, err, tc.expErr)

			if tc.expErr != nil {
				return
			}

			assert.Equal(t, tc.expRes, res)
		})
	}
}

// TestServiceCreate checks the validation, the enrichment saved, the provider it is sent to,
// and that it is marked FAILED when it cannot be sent.
func TestServiceCreate(t *testing.T) {
	ctx := context.Background()
	req := enrichment.CreateEnrichmentRequest{
		FirstName: " Ada ",
		LastName:  "Lovelace ",
		Domain:    " example.com",
		Fields:    []field.Field{field.Email, field.Phone},
	}
	phoneReq := req
	phoneReq.Fields = []field.Field{field.Phone}
	mockErr := gofakeit.Error()
	insertOK := func(*testing.T, enrichment.Enrichment) error { return nil }

	testCases := []struct {
		name string
		req  enrichment.CreateEnrichmentRequest
		// insert, publish and update are the mocks behavior. nil: the method must not be called.
		insert  func(t *testing.T, e enrichment.Enrichment) error
		publish func(t *testing.T, subject string) error
		update  func(t *testing.T, e enrichment.Enrichment) error
		expErr  error
	}{
		{
			name:   "invalid request",
			req:    enrichment.CreateEnrichmentRequest{},
			expErr: enrichment.ErrInvalidInput,
		},
		{
			name:   "insert error",
			req:    req,
			insert: func(*testing.T, enrichment.Enrichment) error { return mockErr },
			expErr: mockErr,
		},
		{
			name: "email asked: saved as PENDING and sent to alpha",
			req:  req,
			insert: func(t *testing.T, e enrichment.Enrichment) error {
				require.NotEqual(t, uuid.Nil, e.ID)
				require.Equal(t, "Ada", e.FirstName)
				require.Equal(t, "Lovelace", e.LastName)
				require.Equal(t, "example.com", e.Domain)
				require.Equal(t, req.Fields, e.Fields)
				require.Equal(t, enrichment.StatusPending, e.Status)
				return nil
			},
			publish: func(t *testing.T, subject string) error {
				require.Equal(t, "enrichment.alpha", subject)
				return nil
			},
		},
		{
			name:   "phone only: sent to beta",
			req:    phoneReq,
			insert: insertOK,
			publish: func(t *testing.T, subject string) error {
				require.Equal(t, "enrichment.beta", subject)
				return nil
			},
		},
		{
			name:    "publish error: marked FAILED",
			req:     req,
			insert:  insertOK,
			publish: func(*testing.T, string) error { return mockErr },
			update: func(t *testing.T, e enrichment.Enrichment) error {
				require.Equal(t, enrichment.StatusFailed, e.Status)
				require.NotEmpty(t, e.Error)
				return nil
			},
			expErr: mockErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior, and keep what was saved and sent
			var inserted enrichment.Enrichment
			var publishedID string
			repo := mocks.NewMockRepository(t)
			pub := mocks.NewMockPublisher(t)
			if tc.insert != nil {
				repo.EXPECT().Insert(ctx, mock.Anything).RunAndReturn(func(_ context.Context, e enrichment.Enrichment) error {
					inserted = e
					return tc.insert(t, e)
				})
			}
			if tc.publish != nil {
				pub.EXPECT().Publish(mock.Anything, mock.Anything).RunAndReturn(func(subject string, data []byte) error {
					publishedID = string(data)
					return tc.publish(t, subject)
				})
			}
			if tc.update != nil {
				repo.EXPECT().Update(ctx, mock.Anything).RunAndReturn(func(_ context.Context, e enrichment.Enrichment) error {
					return tc.update(t, e)
				})
			}
			svc, err := enrichment.Init(repo, pub)
			require.NoError(t, err)

			// call service
			res, err := svc.Create(ctx, tc.req)
			require.ErrorIs(t, err, tc.expErr)

			if tc.expErr != nil {
				return
			}

			assert.Equal(t, inserted, res)
			assert.Equal(t, res.ID.String(), publishedID)
		})
	}
}

// TestServiceGet checks that the id reaches the repository and that its result or error is returned as is.
func TestServiceGet(t *testing.T) {
	ctx := context.Background()
	var mockEnrichment enrichment.Enrichment
	require.NoError(t, gofakeit.Struct(&mockEnrichment))
	mockErr := gofakeit.Error()

	testCases := []struct {
		name string
		// get is the repository behavior.
		get    func(t *testing.T, id uuid.UUID) (enrichment.Enrichment, error)
		expErr error
	}{
		{
			name: "not found is returned",
			get: func(*testing.T, uuid.UUID) (enrichment.Enrichment, error) {
				return enrichment.Enrichment{}, enrichment.ErrNotFound
			},
			expErr: enrichment.ErrNotFound,
		},
		{
			name: "repository error is returned",
			get: func(*testing.T, uuid.UUID) (enrichment.Enrichment, error) {
				return enrichment.Enrichment{}, mockErr
			},
			expErr: mockErr,
		},
		{
			name: "found enrichment is returned",
			get: func(t *testing.T, id uuid.UUID) (enrichment.Enrichment, error) {
				require.Equal(t, mockEnrichment.ID, id)
				return mockEnrichment, nil
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().Get(ctx, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID) (enrichment.Enrichment, error) {
				return tc.get(t, id)
			})
			svc, err := enrichment.Init(repo, mocks.NewMockPublisher(t))
			require.NoError(t, err)

			// call service
			res, err := svc.Get(ctx, mockEnrichment.ID)
			require.ErrorIs(t, err, tc.expErr)

			if tc.expErr != nil {
				return
			}

			assert.Equal(t, mockEnrichment, res)
		})
	}
}

// TestServiceDelete checks that the id reaches the repository and that its error is returned as is.
func TestServiceDelete(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	mockErr := gofakeit.Error()

	testCases := []struct {
		name string
		// delete is the repository behavior.
		delete func(t *testing.T, id uuid.UUID) error
		expErr error
	}{
		{
			name:   "not found is returned",
			delete: func(*testing.T, uuid.UUID) error { return enrichment.ErrNotFound },
			expErr: enrichment.ErrNotFound,
		},
		{
			name:   "repository error is returned",
			delete: func(*testing.T, uuid.UUID) error { return mockErr },
			expErr: mockErr,
		},
		{
			name: "enrichment is deleted",
			delete: func(t *testing.T, got uuid.UUID) error {
				require.Equal(t, id, got)
				return nil
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// set mock behavior
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().Delete(ctx, mock.Anything).RunAndReturn(func(_ context.Context, id uuid.UUID) error {
				return tc.delete(t, id)
			})
			svc, err := enrichment.Init(repo, mocks.NewMockPublisher(t))
			require.NoError(t, err)

			// call service
			err = svc.Delete(ctx, id)
			require.ErrorIs(t, err, tc.expErr)
		})
	}
}
