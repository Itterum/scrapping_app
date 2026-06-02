package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"scraper-platform/services/scheduler/internal/kafka"
	"scraper-platform/services/scheduler/internal/mongo"

	"go.mongodb.org/mongo-driver/bson"
)

type Source struct {
	ID           string `bson:"_id"`
	BaseURL      string `bson:"baseUrl"`
	Type         string `bson:"type"`
	ParserScript string `bson:"parserScript"`
}

type JobRun struct {
	ID         string     `bson:"_id"`
	SourceID   string     `bson:"sourceId"`
	Status     string     `bson:"status"`
	TotalJobs  int        `bson:"totalJobs"`
	Success    int        `bson:"success"`
	Failed     int        `bson:"failed"`
	Pending    int        `bson:"pending"`
	StartedAt  time.Time  `bson:"startedAt"`
	FinishedAt *time.Time `bson:"finishedAt"`
}

type Job struct {
	ID           string    `bson:"_id"`
	RunID        string    `bson:"runId"`
	SourceID     string    `bson:"sourceId"`
	URL          string    `bson:"url"`
	JobType      string    `bson:"jobType"`
	ParserScript string    `bson:"parserScript"`
	ProfileID    string    `bson:"profileId"`
	ProxyID      *string   `bson:"proxyId"`
	Status       string    `bson:"status"`
	Attempt      int       `bson:"attempt"`
	MaxAttempts  int       `bson:"maxAttempts"`
	CreatedAt    time.Time `bson:"createdAt"`
	UpdatedAt    time.Time `bson:"updatedAt"`
}

type ParseJobMessage struct {
	JobID        string  `json:"jobId"`
	RunID        string  `json:"runId"`
	SourceID     string  `json:"sourceId"`
	URL          string  `json:"url"`
	JobType      string  `json:"jobType"`
	ParserScript string  `json:"parserScript"`
	ProfileID    string  `json:"profileId"`
	ProxyID      *string `json:"proxyId"`
	Attempt      int     `json:"attempt"`
	MaxAttempts  int     `json:"maxAttempts"`
	CreatedAt    string  `json:"createdAt"`
}

type Scheduler struct {
	store    *mongo.Store
	producer *kafka.Producer
	logger   *slog.Logger
	interval time.Duration
}

func New(store *mongo.Store, producer *kafka.Producer, logger *slog.Logger, interval time.Duration) *Scheduler {
	return &Scheduler{store: store, producer: producer, logger: logger, interval: interval}
}

func (s *Scheduler) Run(ctx context.Context) error {
	if err := s.Tick(ctx); err != nil {
		s.logger.Error("scheduler tick failed", "error", err)
	}
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.Tick(ctx); err != nil {
				s.logger.Error("scheduler tick failed", "error", err)
			}
		}
	}
}

func (s *Scheduler) Tick(ctx context.Context) error {
	cursor, err := s.store.Collection("sources").Find(ctx, bson.M{"enabled": true})
	if err != nil {
		return fmt.Errorf("find enabled sources: %w", err)
	}
	defer cursor.Close(ctx)

	var sources []Source
	if err := cursor.All(ctx, &sources); err != nil {
		return fmt.Errorf("decode enabled sources: %w", err)
	}
	for _, source := range sources {
		if err := s.scheduleSource(ctx, source); err != nil {
			s.logger.Error("schedule source failed", "sourceId", source.ID, "error", err)
		}
	}
	return nil
}

func (s *Scheduler) scheduleSource(ctx context.Context, source Source) error {
	now := time.Now().UTC()
	runID := fmt.Sprintf("run_%s_%d", source.ID, now.UnixNano())
	jobID := fmt.Sprintf("job_%s_%d", source.ID, now.UnixNano())
	jobType := source.Type
	if jobType == "" {
		jobType = "browser"
	}
	parserScript := source.ParserScript
	if parserScript == "" {
		parserScript = "demo_parser"
	}
	run := JobRun{ID: runID, SourceID: source.ID, Status: "running", TotalJobs: 1, Pending: 1, StartedAt: now}
	job := Job{ID: jobID, RunID: runID, SourceID: source.ID, URL: source.BaseURL, JobType: jobType, ParserScript: parserScript, ProfileID: "default", Status: "pending", Attempt: 1, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	if _, err := s.store.Collection("job_runs").InsertOne(ctx, run); err != nil {
		return fmt.Errorf("insert job run: %w", err)
	}
	if _, err := s.store.Collection("jobs").InsertOne(ctx, job); err != nil {
		return fmt.Errorf("insert job: %w", err)
	}
	msg := ParseJobMessage{JobID: job.ID, RunID: job.RunID, SourceID: job.SourceID, URL: job.URL, JobType: job.JobType, ParserScript: job.ParserScript, ProfileID: job.ProfileID, ProxyID: job.ProxyID, Attempt: job.Attempt, MaxAttempts: job.MaxAttempts, CreatedAt: now.Format(time.RFC3339)}
	if err := s.producer.PublishJSON(ctx, job.ID, msg); err != nil {
		return fmt.Errorf("publish parse job: %w", err)
	}
	s.logger.Info("published parse job", "jobId", job.ID, "runId", run.ID, "sourceId", source.ID, "url", source.BaseURL)
	return nil
}
