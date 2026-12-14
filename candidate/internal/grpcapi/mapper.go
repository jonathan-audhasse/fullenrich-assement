package grpcapi

import (
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/enrichment"
	"fullenrich-light/internal/field"
)

// toCreateRequest converts the gRPC request to the service input.
// Unknown fields become "", which CreateEnrichmentRequest.Validate rejects.
func toCreateRequest(req *enrichmentpb.CreateEnrichmentRequest) enrichment.CreateEnrichmentRequest {
	return enrichment.CreateEnrichmentRequest{
		FirstName: req.GetFirstName(),
		LastName:  req.GetLastName(),
		Domain:    req.GetDomain(),
		Fields:    toModelFields(req.GetFields()),
	}
}

// toListRequest converts the gRPC request to the service input. A status that is not set means no filter.
func toListRequest(req *enrichmentpb.ListEnrichmentsRequest) enrichment.ListEnrichmentsRequest {
	r := enrichment.ListEnrichmentsRequest{Limit: int(req.GetLimit()), Offset: int(req.GetOffset())}
	if req.Status != nil {
		s := toModelStatus(req.GetStatus())
		r.Status = &s
	}
	return r
}

// toModelStatus converts a gRPC status to the domain status. Any other value, STATUS_UNSPECIFIED
// included, keeps its name, which ListEnrichmentsRequest.Validate rejects.
func toModelStatus(s enrichmentpb.Status) enrichment.Status {
	switch s {
	case enrichmentpb.Status_STATUS_PENDING:
		return enrichment.StatusPending
	case enrichmentpb.Status_STATUS_PROCESSING:
		return enrichment.StatusProcessing
	case enrichmentpb.Status_STATUS_DONE:
		return enrichment.StatusDone
	case enrichmentpb.Status_STATUS_FAILED:
		return enrichment.StatusFailed
	default:
		return enrichment.Status(s.String())
	}
}

// toProtoEnrichment converts a domain enrichment to its gRPC message.
func toProtoEnrichment(e enrichment.Enrichment) *enrichmentpb.Enrichment {
	return &enrichmentpb.Enrichment{
		Id:        e.ID.String(),
		FirstName: e.FirstName,
		LastName:  e.LastName,
		Domain:    e.Domain,
		Fields:    toProtoFields(e.Fields),
		Status:    toProtoStatus(e.Status),
		Error:     e.Error,
		CreatedAt: timestamppb.New(e.CreatedAt),
		UpdatedAt: timestamppb.New(e.UpdatedAt),
		Email:     e.Email,
		Phone:     e.Phone,
		Gamertag:  e.Gamertag,
	}
}

func toProtoStatus(s enrichment.Status) enrichmentpb.Status {
	switch s {
	case enrichment.StatusPending:
		return enrichmentpb.Status_STATUS_PENDING
	case enrichment.StatusProcessing:
		return enrichmentpb.Status_STATUS_PROCESSING
	case enrichment.StatusDone:
		return enrichmentpb.Status_STATUS_DONE
	case enrichment.StatusFailed:
		return enrichmentpb.Status_STATUS_FAILED
	default:
		return enrichmentpb.Status_STATUS_UNSPECIFIED
	}
}

var protoFields = map[enrichmentpb.Field]field.Field{
	enrichmentpb.Field_FIELD_EMAIL:    field.Email,
	enrichmentpb.Field_FIELD_PHONE:    field.Phone,
	enrichmentpb.Field_FIELD_GAMERTAG: field.Gamertag,
}

// toModelFields maps unknown values to "", which the service rejects as invalid input.
func toModelFields(in []enrichmentpb.Field) []field.Field {
	out := make([]field.Field, 0, len(in))
	for _, f := range in {
		out = append(out, protoFields[f])
	}
	return out
}

func toProtoFields(in []field.Field) []enrichmentpb.Field {
	out := make([]enrichmentpb.Field, 0, len(in))
	for _, f := range in {
		for p, d := range protoFields {
			if d == f {
				out = append(out, p)
			}
		}
	}
	return out
}

func parseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "id must be a valid UUID")
	}
	return id, nil
}

// toGRPCError maps domain errors to gRPC codes. Internal details are not sent to the client.
func toGRPCError(err error) error {
	switch {
	case errors.Is(err, enrichment.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, enrichment.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		slog.Error("internal error", "error", err)
		return status.Error(codes.Internal, "internal error")
	}
}
