// Package grpcapi exposes the enrichment service over gRPC.
package grpcapi

import (
	"context"
	"log/slog"

	"google.golang.org/grpc"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/enrichment"
)

type Server struct {
	enrichmentpb.UnimplementedEnrichmentServiceServer
	svc enrichment.Service
}

func NewServer(svc enrichment.Service) *Server {
	return &Server{svc: svc}
}

// CreateEnrichment saves a new enrichment and starts its waterfall.
func (s *Server) CreateEnrichment(ctx context.Context, req *enrichmentpb.CreateEnrichmentRequest) (*enrichmentpb.Enrichment, error) {
	slog.Info("creating enrichment", "fields", req.GetFields())
	e, err := s.svc.Create(ctx, toCreateRequest(req))
	if err != nil {
		return nil, toGRPCError(err)
	}
	res := toProtoEnrichment(e)

	slog.Info("enrichment created", "id", e.ID)

	return res, nil
}

// ListEnrichments streams one page of enrichments, newest first.
func (s *Server) ListEnrichments(req *enrichmentpb.ListEnrichmentsRequest, stream grpc.ServerStreamingServer[enrichmentpb.Enrichment]) error {
	slog.Info("listing enrichments", "request", req)
	list, err := s.svc.List(stream.Context(), toListRequest(req))
	if err != nil {
		return toGRPCError(err)
	}
	for _, e := range list {
		if err := stream.Send(toProtoEnrichment(e)); err != nil {
			return err
		}
	}

	slog.Info("enrichments listed", "count", len(list))

	return nil
}

// GetEnrichment returns one enrichment by its id.
func (s *Server) GetEnrichment(ctx context.Context, req *enrichmentpb.GetEnrichmentRequest) (*enrichmentpb.Enrichment, error) {
	slog.Info("getting enrichment", "id", req.GetId())
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}
	e, err := s.svc.Get(ctx, id)
	if err != nil {
		return nil, toGRPCError(err)
	}
	res := toProtoEnrichment(e)

	slog.Info("enrichment found", "id", id)

	return res, nil
}

// DeleteEnrichment deletes one enrichment by its id.
func (s *Server) DeleteEnrichment(ctx context.Context, req *enrichmentpb.DeleteEnrichmentRequest) (*enrichmentpb.DeleteEnrichmentResponse, error) {
	slog.Info("deleting enrichment", "id", req.GetId())
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}
	if err = s.svc.Delete(ctx, id); err != nil {
		return nil, toGRPCError(err)
	}

	slog.Info("enrichment deleted", "id", id)

	return &enrichmentpb.DeleteEnrichmentResponse{}, nil
}
