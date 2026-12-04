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

// QueryAnswer is what the public search API returned for one query: the total match count, the
// book IDs of the returned page in order, and the request ID, node and index version (Design A
// snapshot sequence, empty otherwise) named in the response headers.
type QueryAnswer struct {
	Total        int
	BookIDs      []models.BookID
	RequestID    string
	ServedBy     string
	IndexVersion string
}

// QuerySearcher sends one query to the public search API with the given result limit.
type QuerySearcher interface {
	SearchQuery(ctx context.Context, query string, limit int) (QueryAnswer, error)
}

type IndexedBookLister interface {
	IndexedIDs(ctx context.Context) ([]models.BookID, error)
}

type DatalakeBookLister interface {
	ListDatalakeBooks(ctx context.Context) ([]models.BookID, error)
}

// SearchInstance is one search backend as discovery lists it: its registration ID, the node that
// runs it and the base URL of its API.
type SearchInstance struct {
	ID      string
	Node    string
	BaseURL string
}

// ReadyInstanceLister lists the search instances whose readiness check passes, the pool the
// gateway routes to.
type ReadyInstanceLister interface {
	ReadySearchInstances(ctx context.Context) ([]SearchInstance, error)
}

// InstanceSearcher sends one query straight to one search instance, bypassing the gateway, and
// returns the book IDs of the page it answered.
type InstanceSearcher interface {
	SearchInstance(ctx context.Context, baseURL string, query string, limit int) ([]models.BookID, error)
}
