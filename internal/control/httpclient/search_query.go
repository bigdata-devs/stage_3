package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"boogle-engine/internal/control"
	"boogle-engine/internal/models"
)

var _ control.QuerySearcher = SearchClient{}

type searchPage struct {
	Total   int `json:"total"`
	Results []struct {
		BookID models.BookID `json:"book_id"`
	} `json:"results"`
}

// SearchQuery sends GET /search?q=<query>&limit=<limit> and reads the total, the ordered book IDs
// and the X-Request-ID, X-Served-By and X-Index-Version headers of the answer.
func (client SearchClient) SearchQuery(ctx context.Context, query string, limit int) (control.QueryAnswer, error) {
	target := client.baseURL + "/search?" + url.Values{"q": {query}, "limit": {strconv.Itoa(limit)}}.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return control.QueryAnswer{}, fmt.Errorf("%w: build GET %s: %w", models.ErrPermanent, target, err)
	}
	response, err := client.httpClient.Do(request)
	if err != nil {
		return control.QueryAnswer{}, fmt.Errorf("%w: GET %s: %w", models.ErrTransient, target, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return control.QueryAnswer{}, statusFailure(response, http.MethodGet, target)
	}
	page := searchPage{}
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		return control.QueryAnswer{}, fmt.Errorf("%w: decode GET %s: %w", models.ErrPermanent, target, err)
	}
	return control.QueryAnswer{
		Total:        page.Total,
		BookIDs:      pageBookIDs(page),
		RequestID:    response.Header.Get("X-Request-ID"),
		ServedBy:     response.Header.Get("X-Served-By"),
		IndexVersion: response.Header.Get("X-Index-Version"),
	}, nil
}

func pageBookIDs(page searchPage) []models.BookID {
	bookIDs := make([]models.BookID, 0, len(page.Results))
	for _, result := range page.Results {
		bookIDs = append(bookIDs, result.BookID)
	}
	return bookIDs
}
