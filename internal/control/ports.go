package control

import (
	"context"
	"errors"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

var ErrMissingDependency = errors.New("control use case is missing one of its dependencies")

// TaskBoard is the shared task list as the Control Module sees it: it can only add ingest work
// and read how far each book has got.
type TaskBoard interface {
	Submit(ctx context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error)
	Pipelines(ctx context.Context, bookIDs []models.BookID) (map[models.BookID]tasks.Pipeline, error)
}

type SearchService interface {
	IsPublished(ctx context.Context, bookID models.BookID) (bool, error)
}

type IndexedBookLister interface {
	IndexedIDs(ctx context.Context) ([]models.BookID, error)
}

type DatalakeBookLister interface {
	ListDatalakeBooks(ctx context.Context) ([]models.BookID, error)
}
