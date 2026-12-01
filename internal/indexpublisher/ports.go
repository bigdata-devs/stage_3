// Package indexpublisher publishes complete index snapshots for Design A (DECISIONS.md #25): a
// publish task exports the published index version, uploads it to the shared object store, reads
// it back to prove it is there, and only then moves the snapshot pointer the search instances
// follow.
package indexpublisher

import (
	"context"
	"io"
	"time"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// Published describes the snapshot the pointer names: its sequence, where it lives and what it
// holds. ExportedFrom is the store's time when its export started, so a book indexed after that
// moment is known to be missing from it. PublishedAt is the store's time when the pointer moved to
// it. A zero Sequence means nothing was published yet.
type Published struct {
	Sequence     int
	Key          string
	SHA256       string
	Bytes        int64
	IndexVersion int
	Books        int
	Postings     int
	ExportedFrom time.Time
	PreviousKey  string
	PublishedAt  time.Time
}

// Exporter reads the published index version whole.
type Exporter interface {
	ExportPublishedSnapshot(ctx context.Context) (memindex.Snapshot, error)
}

// SnapshotReader reads snapshot files from the shared object store.
type SnapshotReader interface {
	OpenSnapshot(ctx context.Context, key string) (io.ReadCloser, error)
}

// SnapshotStore keeps snapshot files in the shared object store.
type SnapshotStore interface {
	SnapshotReader
	PutSnapshot(ctx context.Context, key string, path string) error
	DeleteSnapshot(ctx context.Context, key string) error
}

// PointerReader tells which snapshot is published: a zero Published when none is.
type PointerReader interface {
	PublishedSnapshot(ctx context.Context) (Published, error)
}

// Pointer names the published snapshot. AdvanceSnapshot replaces it with next only while it still
// names fromSequence, and reports whether it did.
type Pointer interface {
	PointerReader
	AdvanceSnapshot(ctx context.Context, fromSequence int, next Published) (bool, error)
}

// VersionTarget serves a loaded snapshot from now on, in place of the one it served before.
type VersionTarget interface {
	Swap(sequence int, index *memindex.Index)
}

// Clock tells the time of the store that keeps the task list, the one clock every node shares.
type Clock interface {
	ServerTime(ctx context.Context) (time.Time, error)
}

// IndexChanges are the index updates finished after some moment: when the first and the last of
// them finished. Both are zero when there is none.
type IndexChanges struct {
	First time.Time
	Last  time.Time
}

// IndexActivity tells which index updates finished after a moment, by the store's clock.
type IndexActivity interface {
	IndexedSince(ctx context.Context, since time.Time) (IndexChanges, error)
}

// IndexVersions tells the index version the datamart publishes now.
type IndexVersions interface {
	PublishedVersion(ctx context.Context) (int, error)
}

// PublishQueue is the shared task list as the publication rule needs it: add a publish task, and
// offer one again once it has been failed for at least failedFor.
type PublishQueue interface {
	Submit(ctx context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error)
	ResetFailedTask(ctx context.Context, id tasks.ID, failedFor time.Duration) (bool, error)
}
