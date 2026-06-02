package processor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"scraper-platform/services/result-processor/internal/kafka"
	"scraper-platform/services/result-processor/internal/mongo"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ParseResult struct {
	JobID      string                 `json:"jobId"`
	RunID      string                 `json:"runId"`
	SourceID   string                 `json:"sourceId"`
	URL        string                 `json:"url"`
	Status     string                 `json:"status"`
	Data       map[string]interface{} `json:"data"`
	FinishedAt string                 `json:"finishedAt"`
}

type ErrorDocument struct {
	ID         string    `bson:"_id"`
	JobID      string    `bson:"jobId"`
	RunID      string    `bson:"runId"`
	SourceID   string    `bson:"sourceId"`
	URL        string    `bson:"url"`
	ErrorType  string    `bson:"errorType"`
	Message    string    `bson:"message"`
	OccurredAt time.Time `bson:"occurredAt"`
}

type Processor struct {
	store    *mongo.Store
	consumer *kafka.Consumer
	logger   *slog.Logger
}

func New(store *mongo.Store, consumer *kafka.Consumer, logger *slog.Logger) *Processor {
	return &Processor{store: store, consumer: consumer, logger: logger}
}

func (p *Processor) Run(ctx context.Context) error {
	for {
		msg, err := p.consumer.Fetch(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			p.logger.Error("fetch result failed", "error", err)
			continue
		}
		if err := p.HandleMessage(ctx, msg.Value); err != nil {
			p.logger.Error("handle result failed", "error", err)
			_ = p.writeError(ctx, ParseResult{}, err)
		}
		if err := p.consumer.Commit(ctx, msg); err != nil {
			p.logger.Error("commit result failed", "error", err)
		}
	}
}

func (p *Processor) HandleMessage(ctx context.Context, payload []byte) error {
	var result ParseResult
	if err := json.Unmarshal(payload, &result); err != nil {
		return fmt.Errorf("decode parse result: %w", err)
	}
	if err := validate(result); err != nil {
		_ = p.writeError(ctx, result, err)
		return err
	}
	now := time.Now().UTC()
	finishedAt := now
	if result.FinishedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, result.FinishedAt); err == nil {
			finishedAt = parsed.UTC()
		}
	}
	id := result.SourceID + ":" + result.URL
	update := bson.M{
		"$set": bson.M{
			"sourceId":   result.SourceID,
			"url":        result.URL,
			"data":       result.Data,
			"raw":        result,
			"lastSeenAt": finishedAt,
		},
		"$setOnInsert": bson.M{
			"_id":         id,
			"firstSeenAt": finishedAt,
		},
	}
	if _, err := p.store.Collection("results").UpdateByID(ctx, id, update, options.Update().SetUpsert(true)); err != nil {
		return fmt.Errorf("upsert result: %w", err)
	}
	if _, err := p.store.Collection("jobs").UpdateByID(ctx, result.JobID, bson.M{"$set": bson.M{"status": "success", "updatedAt": now}}); err != nil {
		return fmt.Errorf("update job: %w", err)
	}
	runUpdate := bson.M{
		"$inc": bson.M{"success": 1, "pending": -1},
		"$set": bson.M{"status": "completed", "finishedAt": now},
	}
	if _, err := p.store.Collection("job_runs").UpdateByID(ctx, result.RunID, runUpdate); err != nil {
		return fmt.Errorf("update job run: %w", err)
	}
	p.logger.Info("stored result", "jobId", result.JobID, "runId", result.RunID, "sourceId", result.SourceID, "url", result.URL)
	return nil
}

func validate(result ParseResult) error {
	if result.JobID == "" {
		return errors.New("jobId is required")
	}
	if result.RunID == "" {
		return errors.New("runId is required")
	}
	if result.SourceID == "" {
		return errors.New("sourceId is required")
	}
	if result.URL == "" {
		return errors.New("url is required")
	}
	if result.Status != "success" {
		return fmt.Errorf("unsupported result status %q", result.Status)
	}
	return nil
}

func (p *Processor) writeError(ctx context.Context, result ParseResult, err error) error {
	now := time.Now().UTC()
	doc := ErrorDocument{
		ID:         fmt.Sprintf("processor_%d", now.UnixNano()),
		JobID:      result.JobID,
		RunID:      result.RunID,
		SourceID:   result.SourceID,
		URL:        result.URL,
		ErrorType:  "permanent",
		Message:    err.Error(),
		OccurredAt: now,
	}
	_, insertErr := p.store.Collection("errors").InsertOne(ctx, doc)
	return insertErr
}
