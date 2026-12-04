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

func TestSearchInstanceAsksTheGivenInstance(t *testing.T) {
	url := serveHandler(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/search" || request.URL.Query().Get("q") != "lighthouse" || request.URL.Query().Get("limit") != "100" {
			t.Errorf("request = %s, want /search with q=lighthouse and limit=100", request.URL)
		}
		fmt.Fprint(writer, `{"total":2,"results":[{"book_id":42},{"book_id":7}]}`)
	})

	bookIDs, err := NewInstanceSearchClient(testTimeout).SearchInstance(context.Background(), url+"/", "lighthouse", 100)

	if err != nil || !reflect.DeepEqual(bookIDs, []models.BookID{42, 7}) {
		t.Fatalf("book IDs = %v, %v; want [42 7]", bookIDs, err)
	}
}

func TestSearchInstanceReportsAnInstanceThatIsNotReady(t *testing.T) {
	url := serveStatus(t, http.StatusServiceUnavailable, `{"error":"not_ready"}`)

	if _, err := NewInstanceSearchClient(testTimeout).SearchInstance(context.Background(), url, "lighthouse", 100); !errors.Is(err, models.ErrTransient) {
		t.Fatalf("HTTP 503 gave %v, want ErrTransient", err)
	}
}
