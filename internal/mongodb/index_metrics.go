package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func (reader DatamartReader) CountPublishedBooks(ctx context.Context) (int, error) {
	collections, err := reader.published(ctx)
	if err != nil {
		return 0, err
	}
	count, err := collections.books.CountDocuments(ctx, bson.D{{Key: "status", Value: StatusPublished}})
	if err != nil {
		return 0, fmt.Errorf("count published books: %w", err)
	}
	return int(count), nil
}

func (reader DatamartReader) DataSizeBytes(ctx context.Context) (uint64, error) {
	collections, err := reader.published(ctx)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, collection := range []*mongo.Collection{collections.books, collections.postings} {
		size, err := collectionDataSize(ctx, collection)
		if err != nil {
			return 0, fmt.Errorf("measure size of %s: %w", collection.Name(), err)
		}
		total += size
	}
	return uint64(max(total, 0)), nil
}

func collectionDataSize(ctx context.Context, collection *mongo.Collection) (int64, error) {
	pipeline := bson.A{bson.D{{Key: "$collStats", Value: bson.D{{Key: "storageStats", Value: bson.D{}}}}}}
	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	var stats []struct {
		StorageStats struct {
			Size int64 `bson:"size"`
		} `bson:"storageStats"`
	}
	if err := cursor.All(ctx, &stats); err != nil {
		return 0, err
	}
	if len(stats) == 0 {
		return 0, nil
	}
	return stats[0].StorageStats.Size, nil
}
