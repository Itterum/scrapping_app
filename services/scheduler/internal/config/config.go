package config

import (
	"os"
	"strings"
	"time"
)

type Config struct {
	ServiceName       string
	MongoURI          string
	MongoDatabase     string
	KafkaBrokers      []string
	SchedulerInterval time.Duration
}

func Load() Config {
	return Config{
		ServiceName:       env("SERVICE_NAME", "scheduler"),
		MongoURI:          env("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase:     env("MONGO_DATABASE", "scraper"),
		KafkaBrokers:      splitCSV(env("KAFKA_BROKERS", "localhost:9092")),
		SchedulerInterval: durationEnv("SCHEDULER_INTERVAL", 60*time.Second),
	}
}

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
