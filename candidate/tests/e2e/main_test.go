//go:build e2e

// Package e2e_test tests the whole flow through the gRPC API: API, Postgres, NATS and workers.
// The stack must be running (make run).
package e2e_test

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/config"
)

const (
	// waitTimeout is how long the workers have to finish an enrichment.
	waitTimeout = 10 * time.Second
	waitTick    = 200 * time.Millisecond
	// pingTimeout is how long TestMain waits for the API before giving up.
	pingTimeout = 3 * time.Second
)

// client is the gRPC client shared by the tests. TestMain sets it.
var client enrichmentpb.EnrichmentServiceClient

// TestMain connects to the gRPC API once, and stops early with a clear message when it is not running.
func TestMain(m *testing.M) {
	addr := config.Load().GRPCAddr
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("e2e: connect to %s: %v", addr, err)
	}
	client = enrichmentpb.NewEnrichmentServiceClient(conn)

	if err := ping(); err != nil {
		_ = conn.Close()
		log.Fatalf("e2e: the gRPC API is not reachable at %s, run `make run` first: %v", addr, err)
	}

	code := m.Run()
	_ = conn.Close()
	os.Exit(code)
}

// ping checks that the API answers, with a small List call.
func ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	_, err := listIDs(ctx, &enrichmentpb.ListEnrichmentsRequest{Limit: 1})
	return err
}

// listIDs reads the whole List stream and returns the ids received.
func listIDs(ctx context.Context, req *enrichmentpb.ListEnrichmentsRequest) ([]string, error) {
	stream, err := client.ListEnrichments(ctx, req)
	if err != nil {
		return nil, err
	}
	var ids []string
	for {
		e, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return ids, nil
		}
		if err != nil {
			return nil, err
		}
		ids = append(ids, e.GetId())
	}
}
