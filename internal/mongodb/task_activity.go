package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/tasks"
)

const (
	firstFinished = 1
	lastFinished  = -1
)

var (
	_ indexpublisher.IndexActivity = TaskQueue{}
	_ indexpublisher.PublishQueue  = TaskQueue{}
	_ indexpublisher.IndexVersions = Client{}
)

// IndexedSince reports when the first and the last index task done after since finished, by the
// completion times the server wrote.
func (queue TaskQueue) IndexedSince(ctx context.Context, since time.Time) (indexpublisher.IndexChanges, error) {
	first, err := queue.indexTaskFinished(ctx, since, firstFinished)
	if err != nil {
		return indexpublisher.IndexChanges{}, err
	}
	last, err := queue.indexTaskFinished(ctx, since, lastFinished)
	if err != nil {
		return indexpublisher.IndexChanges{}, err
	}
	return indexpublisher.IndexChanges{First: first, Last: last}, nil
}

func (queue TaskQueue) indexTaskFinished(ctx context.Context, since time.Time, order int) (time.Time, error) {
	filter := bson.D{
		{Key: "kind", Value: string(tasks.KindIndex)},
		{Key: "state", Value: string(tasks.StateDone)},
		{Key: "completed_at", Value: bson.D{{Key: "$gt", Value: since}}},
	}
	found := options.FindOne().
		SetSort(bson.D{{Key: "completed_at", Value: order}}).
		SetProjection(bson.D{{Key: "completed_at", Value: 1}})
	var document taskDocument
	err := queue.collection.FindOne(ctx, filter, found).Decode(&document)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read the index tasks done since %s: %w", since.Format(time.RFC3339Nano), err)
	}
	return document.CompletedAt.UTC(), nil
}
