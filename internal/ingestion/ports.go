package ingestion

import (
	"context"

	"boogle-engine/internal/models"
)

type BookIngester interface {
	Ingest(ctx context.Context, bookID models.BookID) (models.IngestionResult, error)
}

type DatalakeReader interface {
	Locate(ctx context.Context, bookID models.BookID) (models.StoredBook, error)
	ListBookIDs(ctx context.Context) ([]models.BookID, error)
}

type BookFetcher interface {
	FetchBook(ctx context.Context, bookID models.BookID) (models.Book, error)
}

type BookStore interface {
	Locate(ctx context.Context, bookID models.BookID) (models.StoredBook, error)
	Store(ctx context.Context, book models.Book) (models.StoredBook, error)
	ListBookIDs(ctx context.Context) ([]models.BookID, error)
}

type Ports struct {
	Fetcher BookFetcher
	Store   BookStore
}
