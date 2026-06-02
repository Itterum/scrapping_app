package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"scraper-platform/services/result-processor/internal/config"
	"scraper-platform/services/result-processor/internal/kafka"
	"scraper-platform/services/result-processor/internal/mongo"
	"scraper-platform/services/result-processor/internal/processor"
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

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, "parse.results", "result-processors")
	defer consumer.Close()

	err = processor.New(store, consumer, logger).Run(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("result processor stopped", "error", err)
		os.Exit(1)
	}
}
