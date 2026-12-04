package mongodb

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"boogle-engine/internal/control"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// Pipelines reports the steps of every book in bookIDs; a book without tasks gets an empty
// pipeline.
func (queue TaskQueue) Pipelines(ctx context.Context, bookIDs []models.BookID) (map[models.BookID]tasks.Pipeline, error) {
	pipelines := make(map[models.BookID]tasks.Pipeline, len(bookIDs))
	for _, bookID := range bookIDs {
		pipelines[bookID] = tasks.Pipeline{}
	}
	documents, err := queue.find(ctx, bson.D{
		{Key: "kind", Value: bson.D{{Key: "$in", Value: bookKinds()}}},
		{Key: "book_id", Value: bson.D{{Key: "$in", Value: bookIDInts(bookIDs)}}},
	})
	if err != nil {
		return pipelines, err
	}
	for _, document := range documents {
		pipelines[models.BookID(document.BookID)] = document.addTo(pipelines[models.BookID(document.BookID)])
	}
	return pipelines, nil
}

// ResetFailed puts every failed task back as pending with no attempts, and returns the books
// they belong to. Failed publish tasks are offered again too, but name no book.
func (queue TaskQueue) ResetFailed(ctx context.Context) ([]models.BookID, error) {
	failed := bson.D{{Key: "state", Value: string(tasks.StateFailed)}}
	documents, err := queue.find(ctx, append(bson.D{{Key: "kind", Value: bson.D{{Key: "$in", Value: bookKinds()}}}}, failed...))
	if err != nil {
		return []models.BookID{}, err
	}
	if _, err := queue.collection.UpdateMany(ctx, failed, resetToPending()); err != nil {
		return []models.BookID{}, fmt.Errorf("reset failed tasks: %w", err)
	}
	return distinctBooks(documents), nil
}

// ResetFailedTask puts task id back as pending with no attempts if it failed failedFor ago or
// earlier, by the server's clock, and reports whether it did.
func (queue TaskQueue) ResetFailedTask(ctx context.Context, id tasks.ID, failedFor time.Duration) (bool, error) {
	failedLongEnough := bson.D{{Key: "$lte", Value: bson.A{"$completed_at", fromNow(-failedFor)}}}
	filter := bson.D{
		{Key: "_id", Value: string(id)},
		{Key: "state", Value: string(tasks.StateFailed)},
		{Key: "$expr", Value: failedLongEnough},
	}
	result, err := queue.collection.UpdateOne(ctx, filter, resetToPending())
	if err != nil {
		return false, fmt.Errorf("reset failed task %s: %w", id, err)
	}
	return result.ModifiedCount == 1, nil
}

func resetToPending() mongo.Pipeline {
	return mongo.Pipeline{{{Key: "$set", Value: bson.D{
		{Key: "state", Value: string(tasks.StatePending)},
		{Key: "attempts", Value: 0},
		{Key: "not_before", Value: "$$NOW"},
	}}}}
}

// TaskState returns the state of one task and the reason of its last failure; found is false when
// the task was never submitted.
func (queue TaskQueue) TaskState(ctx context.Context, id tasks.ID) (tasks.State, string, bool, error) {
	var document taskDocument
	err := queue.collection.FindOne(ctx, bson.D{{Key: "_id", Value: string(id)}}).Decode(&document)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, fmt.Errorf("read task %s: %w", id, err)
	}
	return tasks.State(document.State), document.LastError, true, nil
}

// IndexedIDs returns, in ascending order, the books whose index task is done.
func (queue TaskQueue) IndexedIDs(ctx context.Context) ([]models.BookID, error) {
	documents, err := queue.find(ctx, bson.D{
		{Key: "kind", Value: string(tasks.KindIndex)},
		{Key: "state", Value: string(tasks.StateDone)},
	})
	if err != nil {
		return []models.BookID{}, err
	}
	return distinctBooks(documents), nil
}

// BookTasks returns every ingest and index task, in book order, for the reconciliation of
// DECISIONS.md #28.
func (queue TaskQueue) BookTasks(ctx context.Context) ([]control.TaskRecord, error) {
	documents, err := queue.find(ctx, bson.D{{Key: "kind", Value: bson.D{{Key: "$in",
		Value: bson.A{string(tasks.KindIngest), string(tasks.KindIndex)}}}}})
	if err != nil {
		return []control.TaskRecord{}, err
	}
	records := make([]control.TaskRecord, 0, len(documents))
	for _, document := range documents {
		records = append(records, control.TaskRecord{Kind: tasks.Kind(document.Kind), BookID: models.BookID(document.BookID),
			State: tasks.State(document.State), Owner: document.Owner, Attempts: document.Attempts,
			ClaimedAt: document.ClaimedAt, CompletedAt: document.CompletedAt, LastError: document.LastError})
	}
	return records, nil
}

func (queue TaskQueue) find(ctx context.Context, filter bson.D) ([]taskDocument, error) {
	cursor, err := queue.collection.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "book_id", Value: 1}}))
	if err != nil {
		return []taskDocument{}, fmt.Errorf("read tasks: %w", err)
	}
	documents := []taskDocument{}
	if err := cursor.All(ctx, &documents); err != nil {
		return []taskDocument{}, fmt.Errorf("decode tasks: %w", err)
	}
	return documents, nil
}

func (document taskDocument) addTo(pipeline tasks.Pipeline) tasks.Pipeline {
	step := tasks.Step{State: tasks.State(document.State)}
	if step.State == tasks.StateDone {
		step.Elapsed = document.CompletedAt.Sub(document.ClaimedAt)
	}
	if tasks.Kind(document.Kind) == tasks.KindIngest {
		pipeline.Ingest = step
	} else {
		pipeline.Index = step
	}
	return pipeline
}

func distinctBooks(documents []taskDocument) []models.BookID {
	bookIDs := []models.BookID{}
	for _, document := range documents {
		bookIDs = append(bookIDs, models.BookID(document.BookID))
	}
	slices.Sort(bookIDs)
	return slices.Compact(bookIDs)
}

func bookKinds() bson.A {
	kinds := bson.A{}
	for _, kind := range tasks.BookKinds {
		kinds = append(kinds, string(kind))
	}
	return kinds
}

func bookIDInts(bookIDs []models.BookID) bson.A {
	values := bson.A{}
	for _, bookID := range bookIDs {
		values = append(values, int(bookID))
	}
	return values
}
