package httpclient

import (
	"context"
	"net/http"
	"strings"
	"time"

	"boogle-engine/internal/models"
)

type BookList struct {
	Count int             `json:"count"`
	Books []models.BookID `json:"books"`
}

// IngestionClient reads the datalake listing of an ingestion worker; the Control Module uses it
// only for -discover, since ingestion work itself goes through the shared task list.
type IngestionClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewIngestionClient(baseURL string, requestTimeout time.Duration) IngestionClient {
	return IngestionClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

func (client IngestionClient) List(ctx context.Context) (BookList, error) {
	var list BookList
	if err := doJSON(ctx, client.httpClient, http.MethodGet, client.baseURL+"/ingest/list", &list); err != nil {
		return BookList{}, err
	}
	return list, nil
}

func (client IngestionClient) ListDatalakeBooks(ctx context.Context) ([]models.BookID, error) {
	list, err := client.List(ctx)
	if err != nil {
		return []models.BookID{}, err
	}
	return list.Books, nil
}
