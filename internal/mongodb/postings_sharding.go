package mongodb

import (
	"context"
	"fmt"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	lowerPostingsZone = "postings-lower"
	upperPostingsZone = "postings-upper"
	postingsShardKey  = "term"
)

func (client Client) prepareVersionCollections(ctx context.Context, version int) error {
	collections := client.collectionsAt(version)
	if err := client.shardPostings(ctx, collections.postings); err != nil {
		return err
	}
	return ensureVersionIndexes(ctx, collections)
}

func (client Client) shardPostings(ctx context.Context, postings *mongo.Collection) error {
	if client.postingsSplitTerm == "" {
		return nil
	}
	namespace := client.database.Name() + "." + postings.Name()
	admin := client.connection.Database("admin")
	for _, command := range postingsShardingCommands(namespace, client.postingsSplitTerm) {
		if err := admin.RunCommand(ctx, command).Err(); err != nil {
			return fmt.Errorf("shard %s at term %q: %w", namespace, client.postingsSplitTerm, err)
		}
	}
	slog.InfoContext(ctx, "[MONGODB] postings sharded by term", "collection", postings.Name(),
		"split_term", client.postingsSplitTerm, "lower_zone", lowerPostingsZone, "upper_zone", upperPostingsZone)
	return nil
}

func postingsShardingCommands(namespace string, splitTerm string) []bson.D {
	return []bson.D{
		postingsZoneRange(namespace, bson.MinKey{}, splitTerm, lowerPostingsZone),
		postingsZoneRange(namespace, splitTerm, bson.MaxKey{}, upperPostingsZone),
		{{Key: "shardCollection", Value: namespace}, {Key: "key", Value: bson.D{{Key: postingsShardKey, Value: 1}}}},
	}
}

func postingsZoneRange(namespace string, lowest any, upperBound any, zone string) bson.D {
	return bson.D{
		{Key: "updateZoneKeyRange", Value: namespace},
		{Key: "min", Value: bson.D{{Key: postingsShardKey, Value: lowest}}},
		{Key: "max", Value: bson.D{{Key: postingsShardKey, Value: upperBound}}},
		{Key: "zone", Value: zone},
	}
}
