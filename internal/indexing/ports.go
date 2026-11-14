package indexing

import (
	"context"

	"boogle-engine/internal/models"
)

type BookIndex interface {
	IndexBook(ctx context.Context, bookID models.BookID) error
	Rebuild(ctx context.Context) (RebuildReport, error)
	Stats() IndexStats
}

type BookSource interface {
	ReadBook(ctx context.Context, bookID models.BookID) (models.Book, error)
	ListBookIDs(ctx context.Context) ([]models.BookID, error)
}

// NextBook yields the books of a rebuild one at a time; it lists the source on its first call, so
// a book stored after that call is not part of the rebuild.
type NextBook func(ctx context.Context) (models.IndexBookInput, bool, error)

// IndexWriter stores books in the index. Rebuild must make concurrent IndexBook calls reach the
// version being built before it first calls next, so no book indexed during a rebuild is lost.
type IndexWriter interface {
	IndexBook(ctx context.Context, input models.IndexBookInput) error
	Rebuild(ctx context.Context, next NextBook) (int, error)
}

type RebuildLease interface {
	Release() error
}

type RebuildLocker interface {
	AcquireRebuildLease(ctx context.Context) (RebuildLease, error)
}

type IndexMetrics interface {
	CountPublishedBooks(ctx context.Context) (int, error)
	DataSizeBytes(ctx context.Context) (uint64, error)
}

type Ports struct {
	Source  BookSource
	Writer  IndexWriter
	Locker  RebuildLocker
	Metrics IndexMetrics
}
