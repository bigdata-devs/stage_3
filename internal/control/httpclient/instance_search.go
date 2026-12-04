package httpclient

import (
	"context"
	"net/http"
	"strings"
	"time"

	"boogle-engine/internal/control"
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

// SearchInstance sends GET <baseURL>/search?q=<query>&limit=<limit> and reads the answer like
// SearchClient.SearchQuery.
func (client InstanceSearchClient) SearchInstance(ctx context.Context, baseURL string, query string, limit int) (control.QueryAnswer, error) {
	instance := SearchClient{baseURL: strings.TrimRight(baseURL, "/"), httpClient: client.httpClient}
	return instance.SearchQuery(ctx, query, limit)
}
