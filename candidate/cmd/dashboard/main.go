// Command dashboard serves a small web page to test the gRPC API by hand.
// It only uses the gRPC contract (proto).
// You do not need to change it.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	enrichmentpb "fullenrich-light/gen/enrichment"
	"fullenrich-light/internal/config"
)

//go:embed index.html
var indexHTML []byte

// expectedFields are the fields the page can ask for, in display order.
// A field that is not in the proto Field enum yet is shown greyed out.
var expectedFields = []string{"FIELD_EMAIL", "FIELD_PHONE", "FIELD_GAMERTAG"}

var (
	jsonOut = protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
)

func main() {
	if err := run(); err != nil {
		slog.Error("dashboard stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()
	addr := os.Getenv("DASHBOARD_ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}

	conn, err := grpc.NewClient(cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	s := &server{client: enrichmentpb.NewEnrichmentServiceClient(conn)}
	httpServer := &http.Server{Addr: addr, Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = httpServer.Shutdown(context.Background())
	}()

	slog.Info("dashboard listening", "url", "http://"+addr)
	if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type server struct {
	client enrichmentpb.EnrichmentServiceClient
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /api/fields", s.fields)
	mux.HandleFunc("GET /api/status-filter", s.statusFilter)
	mux.HandleFunc("GET /api/enrichments", s.list)
	mux.HandleFunc("POST /api/enrichments", s.create)
	mux.HandleFunc("GET /api/enrichments/{id}", s.get)
	mux.HandleFunc("DELETE /api/enrichments/{id}", s.delete)
	return mux
}

func (s *server) index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexHTML)
}

type fieldOption struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
}

// fields returns the expected fields. A field is available when the proto Field enum has it.
func (s *server) fields(w http.ResponseWriter, _ *http.Request) {
	options := make([]fieldOption, 0, len(expectedFields))
	for _, name := range expectedFields {
		_, inProto := enrichmentpb.Field_value[name]
		options = append(options, fieldOption{Name: name, Available: inProto})
	}
	writeJSON(w, http.StatusOK, options)
}

type statusFilter struct {
	Available bool     `json:"available"`
	Statuses  []string `json:"statuses"`
}

// statusFilter tells the page if ListEnrichmentsRequest has a "status" field, and lists the Status values.
func (s *server) statusFilter(w http.ResponseWriter, _ *http.Request) {
	req := (&enrichmentpb.ListEnrichmentsRequest{}).ProtoReflect().Descriptor()
	values := enrichmentpb.Status(0).Descriptor().Values()
	filter := statusFilter{Available: req.Fields().ByName("status") != nil, Statuses: []string{}}
	for i := range values.Len() {
		if v := values.Get(i); v.Number() != 0 {
			filter.Statuses = append(filter.Statuses, string(v.Name()))
		}
	}
	writeJSON(w, http.StatusOK, filter)
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Code: "InvalidArgument", Error: err.Error()})
		return
	}
	req := &enrichmentpb.CreateEnrichmentRequest{}
	if err := jsonIn.Unmarshal(body, req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Code: "InvalidArgument", Error: err.Error()})
		return
	}
	e, err := s.client.CreateEnrichment(r.Context(), req)
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeProto(w, http.StatusCreated, e)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	e, err := s.client.GetEnrichment(r.Context(), &enrichmentpb.GetEnrichmentRequest{Id: r.PathValue("id")})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeProto(w, http.StatusOK, e)
}

func (s *server) delete(w http.ResponseWriter, r *http.Request) {
	_, err := s.client.DeleteEnrichment(r.Context(), &enrichmentpb.DeleteEnrichmentRequest{Id: r.PathValue("id")})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	// Built from JSON: the "status" filter is in the proto only when the candidate adds it.
	params := map[string]any{"limit": queryInt(r, "limit", 50), "offset": queryInt(r, "offset", 0)}
	if st := r.URL.Query().Get("status"); st != "" {
		params["status"] = st
	}
	body, err := json.Marshal(params)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Code: "Internal", Error: err.Error()})
		return
	}
	req := &enrichmentpb.ListEnrichmentsRequest{}
	if err := jsonIn.Unmarshal(body, req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Code: "InvalidArgument", Error: err.Error()})
		return
	}
	stream, err := s.client.ListEnrichments(r.Context(), req)
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	items := []json.RawMessage{}
	for {
		e, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeGRPCError(w, err)
			return
		}
		b, err := jsonOut.Marshal(e)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiError{Code: "Internal", Error: err.Error()})
			return
		}
		items = append(items, b)
	}
	writeJSON(w, http.StatusOK, items)
}

type apiError struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

func writeGRPCError(w http.ResponseWriter, err error) {
	st := status.Convert(err)
	writeJSON(w, httpStatus(st.Code()), apiError{Code: st.Code().String(), Error: st.Message()})
}

func httpStatus(c codes.Code) int {
	switch c {
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	case codes.Unimplemented:
		return http.StatusNotImplemented
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusBadGateway
	}
}

func writeProto(w http.ResponseWriter, code int, m proto.Message) {
	b, err := jsonOut.Marshal(m)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiError{Code: "Internal", Error: err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func queryInt(r *http.Request, key string, fallback int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return fallback
	}
	return n
}
