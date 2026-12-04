package httpclient

import (
	"context"
	"net/http"
	"strings"
	"time"

	"boogle-engine/internal/control"
	"boogle-engine/internal/models"
)

var _ control.InstanceSearcher = InstanceSearchClient{}

// InstanceSearchClient sends search queries straight to any search instance, bypassing the
// gateway, over one shared HTTP client.
type InstanceSearchClient struct {
	httpClient *http.Client
}

func NewInstanceSearchClient(requestTimeout time.Duration) InstanceSearchClient {
	return InstanceSearchClient{httpClient: &http.Client{Timeout: requestTimeout}}
}

// SearchInstance sends GET <baseURL>/search?q=<query>&limit=<limit> and returns the book IDs of
// the page in order.
func (client InstanceSearchClient) SearchInstance(ctx context.Context, baseURL string, query string, limit int) ([]models.BookID, error) {
	instance := SearchClient{baseURL: strings.TrimRight(baseURL, "/"), httpClient: client.httpClient}
	answer, err := instance.SearchQuery(ctx, query, limit)
	if err != nil {
		return []models.BookID{}, err
	}
	return answer.BookIDs, nil
}
