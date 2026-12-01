package httpclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"boogle-engine/internal/models"
)

func TestSearchQueryReadsTotalIDsAndHeaders(t *testing.T) {
	url := serveHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/search" || request.URL.Query().Get("q") != "Moby-Dick whale" || request.URL.Query().Get("limit") != "20" {
			t.Errorf("request = %s, want /search with q=Moby-Dick whale and limit=20", request.URL)
		}
		writer.Header().Set("X-Request-ID", "abc123")
		writer.Header().Set("X-Served-By", "lab-pc-2")
		writer.Header().Set("X-Index-Version", "4")
		fmt.Fprint(writer, `{"query":"Moby-Dick whale","total":7,"results":[{"book_id":2701,"title":"Moby Dick"},{"book_id":11}]}`)
	})

	answer, err := NewSearchClient(url, testTimeout).SearchQuery(context.Background(), "Moby-Dick whale", 20)

	if err != nil {
		t.Fatal(err)
	}
	if answer.Total != 7 || !reflect.DeepEqual(answer.BookIDs, []models.BookID{2701, 11}) ||
		answer.RequestID != "abc123" || answer.ServedBy != "lab-pc-2" || answer.IndexVersion != "4" {
		t.Fatalf("answer = %+v", answer)
	}
}

func TestSearchQueryReturnsAnEmptyPageAsNoIDs(t *testing.T) {
	url := serveStatus(t, http.StatusOK, `{"total":0,"results":[]}`)

	answer, err := NewSearchClient(url, testTimeout).SearchQuery(context.Background(), "zzzzqx", 20)

	if err != nil || answer.Total != 0 || answer.BookIDs == nil || len(answer.BookIDs) != 0 {
		t.Fatalf("answer = %+v, %v; want an empty, non-nil page", answer, err)
	}
}

func TestSearchQueryClassifiesFailures(t *testing.T) {
	url := serveStatus(t, http.StatusServiceUnavailable, `{"error":"no_ready_instance"}`)

	if _, err := NewSearchClient(url, testTimeout).SearchQuery(context.Background(), "alice", 20); !errors.Is(err, models.ErrTransient) {
		t.Fatalf("HTTP 503 gave %v, want ErrTransient", err)
	}
}
