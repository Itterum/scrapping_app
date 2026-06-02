package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	nethttp "net/http"
	"strings"
	"time"

	"scraper-platform/services/api/internal/jobs"
	"scraper-platform/services/api/internal/kafka"
	"scraper-platform/services/api/internal/mongo"
	"scraper-platform/services/api/internal/runs"
	"scraper-platform/services/api/internal/sources"

	"go.mongodb.org/mongo-driver/bson"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Server struct {
	store    *mongo.Store
	producer *kafka.Producer
	logger   *slog.Logger
}

func NewServer(store *mongo.Store, producer *kafka.Producer, logger *slog.Logger) *Server {
	return &Server{store: store, producer: producer, logger: logger}
}

func (s *Server) Routes() nethttp.Handler {
	mux := nethttp.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /sources", s.createSource)
	mux.HandleFunc("GET /sources", s.listSources)
	mux.HandleFunc("POST /jobs", s.createJob)
	mux.HandleFunc("GET /jobs", s.listJobs)
	mux.HandleFunc("GET /runs/", s.getRun)
	mux.HandleFunc("GET /results", s.listResults)
	mux.HandleFunc("GET /openapi.yaml", s.openapi)
	mux.HandleFunc("GET /docs", s.swaggerDocs)
	mux.HandleFunc("GET /docs/", s.swaggerDocs)
	return loggingMiddleware(s.logger, mux)
}

func (s *Server) health(w nethttp.ResponseWriter, _ *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) createSource(w nethttp.ResponseWriter, r *nethttp.Request) {
	var source sources.Source
	if err := json.NewDecoder(r.Body).Decode(&source); err != nil {
		writeError(w, nethttp.StatusBadRequest, "decode source")
		return
	}
	now := time.Now().UTC()
	if source.ID == "" {
		source.ID = "source_" + fmt.Sprint(now.UnixNano())
	}
	if source.Type == "" {
		source.Type = "browser"
	}
	if source.ParserScript == "" {
		source.ParserScript = "demo_parser"
	}
	if source.Concurrency == 0 {
		source.Concurrency = 1
	}
	if source.RateLimitPerMinute == 0 {
		source.RateLimitPerMinute = 10
	}
	source.CreatedAt = now
	source.UpdatedAt = now
	_, err := s.store.Collection("sources").ReplaceOne(
		r.Context(),
		bson.M{"_id": source.ID},
		source,
		options.Replace().SetUpsert(true),
	)
	if err != nil {
		s.logger.Error("save source", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "save source")
		return
	}
	writeJSON(w, nethttp.StatusCreated, source)
}

func (s *Server) listSources(w nethttp.ResponseWriter, r *nethttp.Request) {
	var out []sources.Source
	if err := findAll(r.Context(), s.store.Collection("sources"), bson.M{}, &out); err != nil {
		s.logger.Error("list sources", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "list sources")
		return
	}
	writeJSON(w, nethttp.StatusOK, out)
}

func (s *Server) createJob(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req struct {
		SourceID string `json:"sourceId"`
		URL      string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nethttp.StatusBadRequest, "decode job")
		return
	}
	if req.SourceID == "" || req.URL == "" {
		writeError(w, nethttp.StatusBadRequest, "sourceId and url are required")
		return
	}
	now := time.Now().UTC()
	runID := "run_manual_" + fmt.Sprint(now.UnixNano())
	jobID := "job_manual_" + fmt.Sprint(now.UnixNano())
	run := runs.JobRun{ID: runID, SourceID: req.SourceID, Status: "running", TotalJobs: 1, Pending: 1, StartedAt: now}
	job := jobs.Job{ID: jobID, RunID: runID, SourceID: req.SourceID, URL: req.URL, JobType: "browser", ParserScript: "demo_parser", ProfileID: "default", Status: "pending", Attempt: 1, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	if _, err := s.store.Collection("job_runs").InsertOne(r.Context(), run); err != nil {
		s.logger.Error("create run", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "create run")
		return
	}
	if _, err := s.store.Collection("jobs").InsertOne(r.Context(), job); err != nil {
		s.logger.Error("create job", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "create job")
		return
	}
	msg := jobs.ParseJobMessage{JobID: job.ID, RunID: job.RunID, SourceID: job.SourceID, URL: job.URL, JobType: job.JobType, ParserScript: job.ParserScript, ProfileID: job.ProfileID, ProxyID: job.ProxyID, Attempt: job.Attempt, MaxAttempts: job.MaxAttempts, CreatedAt: now.Format(time.RFC3339)}
	if err := s.producer.PublishJSON(r.Context(), job.ID, msg); err != nil {
		s.logger.Error("publish job", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "publish job")
		return
	}
	writeJSON(w, nethttp.StatusCreated, job)
}

func (s *Server) listJobs(w nethttp.ResponseWriter, r *nethttp.Request) {
	var out []jobs.Job
	if err := findAll(r.Context(), s.store.Collection("jobs"), bson.M{}, &out); err != nil {
		s.logger.Error("list jobs", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "list jobs")
		return
	}
	writeJSON(w, nethttp.StatusOK, out)
}

func (s *Server) getRun(w nethttp.ResponseWriter, r *nethttp.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/runs/")
	if id == "" {
		writeError(w, nethttp.StatusBadRequest, "run id is required")
		return
	}
	var run runs.JobRun
	err := s.store.Collection("job_runs").FindOne(r.Context(), bson.M{"_id": id}).Decode(&run)
	if err != nil {
		writeError(w, nethttp.StatusNotFound, "run not found")
		return
	}
	writeJSON(w, nethttp.StatusOK, run)
}

func (s *Server) listResults(w nethttp.ResponseWriter, r *nethttp.Request) {
	var out []map[string]interface{}
	if err := findAll(r.Context(), s.store.Collection("results"), bson.M{}, &out); err != nil {
		s.logger.Error("list results", "error", err)
		writeError(w, nethttp.StatusInternalServerError, "list results")
		return
	}
	writeJSON(w, nethttp.StatusOK, out)
}

func (s *Server) openapi(w nethttp.ResponseWriter, _ *nethttp.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write(openapiSpec)
}

func (s *Server) swaggerDocs(w nethttp.ResponseWriter, _ *nethttp.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write([]byte(swaggerHTML))
}

func findAll(ctx context.Context, collection *mongodriver.Collection, filter interface{}, out interface{}) error {
	cursor, err := collection.Find(ctx, filter, options.Find())
	if err != nil {
		return fmt.Errorf("find documents: %w", err)
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, out); err != nil {
		return fmt.Errorf("decode documents: %w", err)
	}
	return nil
}

func writeJSON(w nethttp.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w nethttp.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func loggingMiddleware(logger *slog.Logger, next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("http request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
	})
}
