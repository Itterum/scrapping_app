package config

import (
	"os"
	"strings"
	"time"
)

type Config struct {
	ServiceName   string
	HTTPAddr      string
	MongoURI      string
	MongoDatabase string
	KafkaBrokers  []string
}

func Load() Config {
	return Config{
		ServiceName:   env("SERVICE_NAME", "api"),
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		MongoURI:      env("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase: env("MONGO_DATABASE", "scraper"),
		KafkaBrokers:  splitCSV(env("KAFKA_BROKERS", "localhost:9092")),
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

func ShutdownTimeout() time.Duration {
	return 10 * time.Second
}
