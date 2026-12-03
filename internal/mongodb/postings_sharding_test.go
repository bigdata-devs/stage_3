package mongodb

import (
	"context"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestPostingsShardingCommandsSetBothZonesBeforeSharding(t *testing.T) {
	commands := postingsShardingCommands("boogle.postings_v3", "lentement")

	want := []bson.D{
		{
			{Key: "updateZoneKeyRange", Value: "boogle.postings_v3"},
			{Key: "min", Value: bson.D{{Key: "term", Value: bson.MinKey{}}}},
			{Key: "max", Value: bson.D{{Key: "term", Value: "lentement"}}},
			{Key: "zone", Value: "postings-lower"},
		},
		{
			{Key: "updateZoneKeyRange", Value: "boogle.postings_v3"},
			{Key: "min", Value: bson.D{{Key: "term", Value: "lentement"}}},
			{Key: "max", Value: bson.D{{Key: "term", Value: bson.MaxKey{}}}},
			{Key: "zone", Value: "postings-upper"},
		},
		{
			{Key: "shardCollection", Value: "boogle.postings_v3"},
			{Key: "key", Value: bson.D{{Key: "term", Value: 1}}},
		},
	}
	if !reflect.DeepEqual(commands, want) {
		t.Fatalf("commands = %v, want %v", commands, want)
	}
}

func TestShardPostingsDoesNothingWithoutSplitTerm(t *testing.T) {
	if err := (Client{}).shardPostings(context.Background(), nil); err != nil {
		t.Fatalf("shardPostings without a split term = %v, want nil", err)
	}
}
