package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

const TasksCollection = "tasks"

var taskIndexes = []mongo.IndexModel{
	{Keys: bson.D{{Key: "kind", Value: 1}, {Key: "state", Value: 1}, {Key: "not_before", Value: 1}}},
	{Keys: bson.D{{Key: "book_id", Value: 1}}},
	{Keys: bson.D{{Key: "kind", Value: 1}, {Key: "state", Value: 1}, {Key: "completed_at", Value: 1}}},
}

type taskDocument struct {
	ID          string    `bson:"_id"`
	Kind        string    `bson:"kind"`
	BookID      int       `bson:"book_id"`
	State       string    `bson:"state"`
	Owner       string    `bson:"owner"`
	Token       int64     `bson:"token"`
	Attempts    int       `bson:"attempts"`
	ClaimedAt   time.Time `bson:"claimed_at"`
	CompletedAt time.Time `bson:"completed_at"`
	LastError   string    `bson:"last_error"`
}

// TaskQueue keeps the shared task list in the tasks collection. Every time it writes is the
// server's ($$NOW), so leases do not depend on the clocks of the workers.
type TaskQueue struct {
	collection *mongo.Collection
}

func NewTaskQueue(client Client) TaskQueue {
	return TaskQueue{collection: client.database.Collection(TasksCollection)}
}

func (queue TaskQueue) Submit(ctx context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error) {
	if len(bookIDs) == 0 {
		return 0, nil
	}
	writes := make([]mongo.WriteModel, 0, len(bookIDs))
	for _, bookID := range bookIDs {
		writes = append(writes, mongo.NewUpdateOneModel().
			SetFilter(bson.D{{Key: "_id", Value: string(tasks.IDFor(kind, bookID))}}).
			SetUpdate(submitPipeline(kind, bookID)).
			SetUpsert(true))
	}
	result, err := queue.collection.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(false))
	if err != nil {
		return 0, fmt.Errorf("submit %d %s tasks: %w", len(bookIDs), kind, err)
	}
	return int(result.UpsertedCount), nil
}

func submitPipeline(kind tasks.Kind, bookID models.BookID) mongo.Pipeline {
	return mongo.Pipeline{{{Key: "$set", Value: bson.D{
		{Key: "kind", Value: string(kind)},
		{Key: "book_id", Value: int(bookID)},
		{Key: "state", Value: ifMissing("$state", string(tasks.StatePending))},
		{Key: "token", Value: ifMissing("$token", int64(0))},
		{Key: "attempts", Value: ifMissing("$attempts", 0)},
		{Key: "not_before", Value: ifMissing("$not_before", "$$NOW")},
		{Key: "created_at", Value: ifMissing("$created_at", "$$NOW")},
	}}}}
}

func (queue TaskQueue) Claim(ctx context.Context, kind tasks.Kind, owner string, lease time.Duration) (tasks.Task, bool, error) {
	claim := mongo.Pipeline{{{Key: "$set", Value: bson.D{
		{Key: "state", Value: string(tasks.StateClaimed)},
		{Key: "owner", Value: owner},
		{Key: "token", Value: bson.D{{Key: "$add", Value: bson.A{"$token", 1}}}},
		{Key: "attempts", Value: bson.D{{Key: "$add", Value: bson.A{"$attempts", 1}}}},
		{Key: "lease_until", Value: fromNow(lease)},
		{Key: "claimed_at", Value: "$$NOW"},
	}}}}
	oldestFirst := options.FindOneAndUpdate().
		SetSort(bson.D{{Key: "not_before", Value: 1}, {Key: "_id", Value: 1}}).
		SetReturnDocument(options.After)
	var document taskDocument
	err := queue.collection.FindOneAndUpdate(ctx, claimableFilter(kind), claim, oldestFirst).Decode(&document)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return tasks.Task{}, false, nil
	}
	if err != nil {
		return tasks.Task{}, false, fmt.Errorf("claim a %s task: %w", kind, err)
	}
	return document.task(), true, nil
}

func claimableFilter(kind tasks.Kind) bson.D {
	waitOver := bson.D{{Key: "$lte", Value: bson.A{
		bson.D{{Key: "$cond", Value: bson.A{
			bson.D{{Key: "$eq", Value: bson.A{"$state", string(tasks.StatePending)}}}, "$not_before", "$lease_until",
		}}},
		"$$NOW",
	}}}
	return bson.D{
		{Key: "kind", Value: string(kind)},
		{Key: "state", Value: bson.D{{Key: "$in", Value: bson.A{string(tasks.StatePending), string(tasks.StateClaimed)}}}},
		{Key: "$expr", Value: waitOver},
	}
}

func (queue TaskQueue) Renew(ctx context.Context, task tasks.Task, lease time.Duration) error {
	return queue.changeClaimed(ctx, task, "renew", bson.D{{Key: "lease_until", Value: fromNow(lease)}})
}

func (queue TaskQueue) Complete(ctx context.Context, task tasks.Task) error {
	return queue.changeClaimed(ctx, task, "complete", bson.D{
		{Key: "state", Value: string(tasks.StateDone)},
		{Key: "completed_at", Value: "$$NOW"},
	})
}

func (queue TaskQueue) Retry(ctx context.Context, task tasks.Task, reason string, delay time.Duration) error {
	return queue.changeClaimed(ctx, task, "retry", bson.D{
		{Key: "state", Value: string(tasks.StatePending)},
		{Key: "last_error", Value: reason},
		{Key: "not_before", Value: fromNow(delay)},
	})
}

func (queue TaskQueue) Fail(ctx context.Context, task tasks.Task, reason string) error {
	return queue.changeClaimed(ctx, task, "fail", bson.D{
		{Key: "state", Value: string(tasks.StateFailed)},
		{Key: "last_error", Value: reason},
		{Key: "completed_at", Value: "$$NOW"},
	})
}

func (queue TaskQueue) changeClaimed(ctx context.Context, task tasks.Task, operation string, fields bson.D) error {
	filter := bson.D{
		{Key: "_id", Value: string(task.ID)},
		{Key: "state", Value: string(tasks.StateClaimed)},
		{Key: "token", Value: task.Token},
	}
	result, err := queue.collection.UpdateOne(ctx, filter, mongo.Pipeline{{{Key: "$set", Value: fields}}})
	if err != nil {
		return fmt.Errorf("%s task %s: %w", operation, task.ID, err)
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("%s task %s with token %d: %w", operation, task.ID, task.Token, tasks.ErrLeaseLost)
	}
	return nil
}

func (document taskDocument) task() tasks.Task {
	return tasks.Task{
		ID:       tasks.ID(document.ID),
		Kind:     tasks.Kind(document.Kind),
		BookID:   models.BookID(document.BookID),
		Owner:    document.Owner,
		Token:    document.Token,
		Attempts: document.Attempts,
	}
}

func ifMissing(field string, fallback any) bson.D {
	return bson.D{{Key: "$ifNull", Value: bson.A{field, fallback}}}
}

func fromNow(duration time.Duration) bson.D {
	return bson.D{{Key: "$add", Value: bson.A{"$$NOW", duration.Milliseconds()}}}
}
