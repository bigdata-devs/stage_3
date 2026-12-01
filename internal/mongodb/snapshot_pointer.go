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
)

// SnapshotsCollection holds the Design A snapshot pointer (DECISIONS.md #25): one document that
// names the published index snapshot and where it lives in the object store.
const SnapshotsCollection = "index_snapshots"

const snapshotPointerID = "current"

var (
	_ indexpublisher.Pointer = SnapshotPointer{}
	_ indexpublisher.Clock   = SnapshotPointer{}
)

type snapshotPointerDocument struct {
	ID           string    `bson:"_id"`
	Sequence     int       `bson:"sequence"`
	Key          string    `bson:"key"`
	SHA256       string    `bson:"sha256"`
	Bytes        int64     `bson:"bytes"`
	IndexVersion int       `bson:"index_version"`
	Books        int       `bson:"books"`
	Postings     int       `bson:"postings"`
	ExportedFrom time.Time `bson:"exported_from"`
	PreviousKey  string    `bson:"previous_key"`
	PublishedAt  time.Time `bson:"published_at"`
}

// SnapshotPointer keeps the Design A snapshot pointer in the datamart and tells the datamart's
// own time, the clock every node shares.
type SnapshotPointer struct {
	client Client
}

// NewSnapshotPointer returns the snapshot pointer of client's database.
func NewSnapshotPointer(client Client) SnapshotPointer {
	return SnapshotPointer{client: client}
}

func (pointer SnapshotPointer) collection() *mongo.Collection {
	return pointer.client.database.Collection(SnapshotsCollection)
}

// PublishedSnapshot returns the snapshot the pointer names, or a zero Published when nothing was
// published yet.
func (pointer SnapshotPointer) PublishedSnapshot(ctx context.Context) (indexpublisher.Published, error) {
	var document snapshotPointerDocument
	err := pointer.collection().FindOne(ctx, bson.D{{Key: "_id", Value: snapshotPointerID}}).Decode(&document)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return indexpublisher.Published{}, nil
	}
	if err != nil {
		return indexpublisher.Published{}, fmt.Errorf("read the snapshot pointer: %w", err)
	}
	return document.published(), nil
}

// AdvanceSnapshot makes the pointer name next, in one write that only applies while the pointer
// still names fromSequence (zero: nothing published yet). It reports whether it moved the pointer.
func (pointer SnapshotPointer) AdvanceSnapshot(ctx context.Context, fromSequence int, next indexpublisher.Published) (bool, error) {
	filter := bson.D{{Key: "_id", Value: snapshotPointerID}, {Key: "sequence", Value: fromSequence}}
	result, err := pointer.collection().UpdateOne(ctx, filter, advanceUpdate(next), options.UpdateOne().SetUpsert(fromSequence == 0))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("advance the snapshot pointer from %d to %d: %w", fromSequence, next.Sequence, err)
	}
	return result.MatchedCount+result.UpsertedCount == 1, nil
}

func advanceUpdate(next indexpublisher.Published) mongo.Pipeline {
	return mongo.Pipeline{{{Key: "$set", Value: bson.D{
		{Key: "sequence", Value: next.Sequence},
		{Key: "key", Value: next.Key},
		{Key: "sha256", Value: next.SHA256},
		{Key: "bytes", Value: next.Bytes},
		{Key: "index_version", Value: next.IndexVersion},
		{Key: "books", Value: next.Books},
		{Key: "postings", Value: next.Postings},
		{Key: "exported_from", Value: next.ExportedFrom},
		{Key: "previous_key", Value: next.PreviousKey},
		{Key: "published_at", Value: "$$NOW"},
	}}}}
}

// ServerTime returns the datamart's current time, as its hello command reports it.
func (pointer SnapshotPointer) ServerTime(ctx context.Context) (time.Time, error) {
	var reply struct {
		LocalTime time.Time `bson:"localTime"`
	}
	if err := pointer.client.database.RunCommand(ctx, bson.D{{Key: "hello", Value: 1}}).Decode(&reply); err != nil {
		return time.Time{}, fmt.Errorf("read the datamart time: %w", err)
	}
	if reply.LocalTime.IsZero() {
		return time.Time{}, errors.New("read the datamart time: the hello reply has no localTime")
	}
	return reply.LocalTime.UTC(), nil
}

func (document snapshotPointerDocument) published() indexpublisher.Published {
	return indexpublisher.Published{
		Sequence: document.Sequence, Key: document.Key, SHA256: document.SHA256, Bytes: document.Bytes,
		IndexVersion: document.IndexVersion, Books: document.Books, Postings: document.Postings,
		ExportedFrom: document.ExportedFrom.UTC(), PreviousKey: document.PreviousKey,
		PublishedAt: document.PublishedAt.UTC(),
	}
}
