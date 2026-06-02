package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"scraper-platform/services/scheduler/internal/config"
	"scraper-platform/services/scheduler/internal/kafka"
	"scraper-platform/services/scheduler/internal/mongo"
	"scraper-platform/services/scheduler/internal/scheduler"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := mongo.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		logger.Error("mongo connect failed", "error", err)
		os.Exit(1)
	}
	defer store.Close(context.Background())

	producer := kafka.NewProducer(cfg.KafkaBrokers, "parse.jobs")
	defer producer.Close()

	err = scheduler.New(store, producer, logger, cfg.SchedulerInterval).Run(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("scheduler stopped", "error", err)
		os.Exit(1)
	}
}
