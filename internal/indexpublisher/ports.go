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
)

// Published describes the snapshot the pointer names: its sequence, where it lives and what it
// holds. ExportedFrom is the store's time when its export started, so a book indexed after that
// moment is known to be missing from it. A zero Sequence means nothing was published yet.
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
}

// Exporter reads the published index version whole.
type Exporter interface {
	ExportPublishedSnapshot(ctx context.Context) (memindex.Snapshot, error)
}

// SnapshotStore keeps snapshot files in the shared object store.
type SnapshotStore interface {
	PutSnapshot(ctx context.Context, key string, path string) error
	OpenSnapshot(ctx context.Context, key string) (io.ReadCloser, error)
	DeleteSnapshot(ctx context.Context, key string) error
}

// Pointer names the published snapshot. AdvanceSnapshot replaces it with next only while it still
// names fromSequence, and reports whether it did.
type Pointer interface {
	PublishedSnapshot(ctx context.Context) (Published, error)
	AdvanceSnapshot(ctx context.Context, fromSequence int, next Published) (bool, error)
}

// Clock tells the time of the store that keeps the task list, the one clock every node shares.
type Clock interface {
	ServerTime(ctx context.Context) (time.Time, error)
}
