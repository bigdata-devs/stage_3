package mongodb

import (
	"context"
	"fmt"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	StatusPending   = "pending"
	StatusPublished = "published"
)

var bookFilterIndexes = []mongo.IndexModel{
	{Keys: bson.D{
		{Key: "author", Value: 1},
		{Key: "language", Value: 1},
		{Key: "publication_year", Value: 1},
	}},
	{Keys: bson.D{{Key: "language", Value: 1}}},
	{Keys: bson.D{{Key: "publication_year", Value: 1}}},
}

var postingIndexes = []mongo.IndexModel{
	{Keys: bson.D{{Key: "term", Value: 1}, {Key: "book_id", Value: 1}}, Options: options.Index().SetUnique(true)},
	{Keys: bson.D{{Key: "book_id", Value: 1}}},
}

func (client Client) EnsureIndexes(ctx context.Context) error {
	pointer, err := client.ensureVersionPointer(ctx)
	if err != nil {
		return err
	}
	for _, version := range pointer.writableVersions() {
		if err := ensureVersionIndexes(ctx, client.collectionsAt(version)); err != nil {
			return err
		}
	}
	if _, err := client.database.Collection(TasksCollection).Indexes().CreateMany(ctx, taskIndexes); err != nil {
		return fmt.Errorf("ensure indexes of %s: %w", TasksCollection, err)
	}
	slog.Info("mongodb indexes ready", "index_version", pointer.Current, "building", pointer.Building)
	return nil
}

func ensureVersionIndexes(ctx context.Context, collections versionCollections) error {
	if _, err := collections.books.Indexes().CreateMany(ctx, bookFilterIndexes); err != nil {
		return fmt.Errorf("ensure indexes of %s: %w", collections.books.Name(), err)
	}
	if _, err := collections.postings.Indexes().CreateMany(ctx, postingIndexes); err != nil {
		return fmt.Errorf("ensure indexes of %s: %w", collections.postings.Name(), err)
	}
	return nil
}
