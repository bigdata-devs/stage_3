package httpclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"boogle-engine/internal/models"
)

func TestListReturnsEveryCompleteBook(t *testing.T) {
	url := serveHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/ingest/list" {
			t.Errorf("request = %s %s, want GET /ingest/list", request.Method, request.URL.Path)
		}
		fmt.Fprint(writer, `{"count":3,"books":[5,17,1342]}`)
	})

	books, err := NewIngestionClient(url, testTimeout).ListDatalakeBooks(context.Background())

	if err != nil || !slices.Equal(books, []models.BookID{5, 17, 1342}) {
		t.Fatalf("ListDatalakeBooks = %v, %v; want [5 17 1342]", books, err)
	}
}

func TestListOnEmptyDatalakeDecodesEmptySlice(t *testing.T) {
	url := serveStatus(t, http.StatusOK, `{"count":0,"books":[]}`)

	list, err := NewIngestionClient(url, testTimeout).List(context.Background())

	if err != nil || list.Count != 0 || list.Books == nil || len(list.Books) != 0 {
		t.Fatalf("List = %+v, %v; want a non-nil empty slice", list, err)
	}
}

func TestListReportsAnUnavailableServiceAsTransient(t *testing.T) {
	url := serveStatus(t, http.StatusServiceUnavailable, "")

	if _, err := NewIngestionClient(url, testTimeout).ListDatalakeBooks(context.Background()); !errors.Is(err, models.ErrTransient) {
		t.Fatalf("ListDatalakeBooks = %v, want models.ErrTransient", err)
	}
}
