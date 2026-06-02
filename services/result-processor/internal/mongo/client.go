package mongo

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Store struct {
	client *mongo.Client
	db     *mongo.Database
}

func Connect(ctx context.Context, uri, database string) (*Store, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("ping mongo: %w", err)
	}
	store := &Store{client: client, db: client.Database(database)}
	if err := store.EnsureIndexes(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

func (s *Store) Collection(name string) *mongo.Collection {
	return s.db.Collection(name)
}

func (s *Store) EnsureIndexes(ctx context.Context) error {
	indexes := map[string][]mongo.IndexModel{
		"sources":  {{Keys: bson.D{{Key: "enabled", Value: 1}}}},
		"jobs":     {{Keys: bson.D{{Key: "sourceId", Value: 1}}}},
		"job_runs": {{Keys: bson.D{{Key: "sourceId", Value: 1}}}},
		"results": {
			{Keys: bson.D{{Key: "sourceId", Value: 1}}},
			{Keys: bson.D{{Key: "url", Value: 1}}},
		},
		"errors": {{Keys: bson.D{{Key: "runId", Value: 1}}}},
	}
	for name, models := range indexes {
		if _, err := s.Collection(name).Indexes().CreateMany(ctx, models); err != nil {
			return fmt.Errorf("create indexes for %s: %w", name, err)
		}
	}
	return nil
}
