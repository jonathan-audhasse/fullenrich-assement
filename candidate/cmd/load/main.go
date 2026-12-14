// Command load creates many enrichments through the gRPC API, waits, then prints a summary.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/config"
)

func main() {
	n := flag.Int("n", 100, "number of enrichments to create")
	wait := flag.Duration("wait", 3*time.Second, "time to wait for the workers")
	flag.Parse()

	conn, err := grpc.NewClient(config.Load().GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := enrichmentpb.NewEnrichmentServiceClient(conn)
	ctx := context.Background()

	ids := map[string]bool{}
	for range *n {
		p := gofakeit.Person()
		e, err := client.CreateEnrichment(ctx, &enrichmentpb.CreateEnrichmentRequest{
			FirstName: p.FirstName,
			LastName:  p.LastName,
			Domain:    gofakeit.DomainName(),
			Fields:    randomFields(),
		})
		if err != nil {
			log.Fatalf("create enrichment: %v", err)
		}
		ids[jsonField(e, "id")] = true
	}
	fmt.Printf("created %d enrichments, waiting %s...\n", len(ids), *wait)
	time.Sleep(*wait)

	byStatus := map[string]int{}
	failures := map[string]int{}
	for offset := 0; ; offset += 100 {
		stream, err := client.ListEnrichments(ctx, &enrichmentpb.ListEnrichmentsRequest{Limit: 100, Offset: int32(offset)})
		if err != nil {
			log.Fatalf("list enrichments: %v", err)
		}
		received := 0
		for {
			e, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				log.Fatalf("list enrichments: %v", err)
			}
			received++
			if !ids[jsonField(e, "id")] {
				continue
			}
			byStatus[jsonField(e, "status")]++
			if msg := jsonField(e, "error"); msg != "" {
				failures[msg]++
			}
		}
		if received < 100 {
			break
		}
	}

	for status, count := range byStatus {
		fmt.Printf("%-18s %d\n", status, count)
	}
	for msg, count := range failures {
		fmt.Printf("error %q: %d\n", msg, count)
	}
}

// jsonField reads a field by its proto name, like the dashboard does.
// The Enrichment message is defined by the candidate, so its Go getters are not known here.
func jsonField(m proto.Message, name string) string {
	b, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(m)
	if err != nil {
		return ""
	}
	var fields map[string]any
	if err := json.Unmarshal(b, &fields); err != nil {
		return ""
	}
	s, _ := fields[name].(string)
	return s
}

// randomFields asks for the email, the phone, or both.
func randomFields() []enrichmentpb.Field {
	choices := [][]enrichmentpb.Field{
		{enrichmentpb.Field_FIELD_EMAIL},
		{enrichmentpb.Field_FIELD_PHONE},
		{enrichmentpb.Field_FIELD_EMAIL, enrichmentpb.Field_FIELD_PHONE},
	}
	return choices[gofakeit.Number(0, len(choices)-1)]
}
