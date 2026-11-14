package bookmirror

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"boogle-engine/internal/crawler"
)

const sampleBook = "Title: Pride and Prejudice\n*** START OF THE PROJECT GUTENBERG EBOOK 1342 ***\nIt is a truth\n" +
	"*** END OF THE PROJECT GUTENBERG EBOOK 1342 ***\n"

func newTestDirectory(t *testing.T) Directory {
	t.Helper()
	directory, err := NewDirectory(filepath.Join(t.TempDir(), "mirror"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return directory
}

func TestWriteThenReadUsesTheGutenbergLayout(t *testing.T) {
	directory := newTestDirectory(t)
	if err := directory.Write(1342, []byte(sampleBook)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory.root, "1342", "pg1342.txt")); err != nil {
		t.Fatalf("file not at the Gutenberg path: %v", err)
	}
	content, found, err := directory.Read(1342)
	if err != nil || !found || string(content) != sampleBook {
		t.Fatalf("unexpected read: found=%v err=%v content=%q", found, err, content)
	}
}

func TestReadOfAMissingBookIsNotAnError(t *testing.T) {
	content, found, err := newTestDirectory(t).Read(84)
	if err != nil || found || content != nil {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}
}

func TestCrawlerDownloadsFromTheServedMirror(t *testing.T) {
	directory := newTestDirectory(t)
	if err := directory.Write(1342, []byte(sampleBook)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	server := httptest.NewServer(directory.Handler())
	t.Cleanup(server.Close)
	book, err := crawler.NewGutenbergClient(server.URL, 5*time.Second).FetchBook(context.Background(), 1342)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if book.ID != 1342 || !strings.HasSuffix(book.Body, "It is a truth") {
		t.Fatalf("unexpected book %+v", book)
	}
}

func TestHandlerAnswersHealthAndRefusesListingsAndMissingBooks(t *testing.T) {
	server := httptest.NewServer(newTestDirectory(t).Handler())
	t.Cleanup(server.Close)
	expectations := map[string]int{"/healthz": http.StatusOK, "/": http.StatusNotFound, "/84/pg84.txt": http.StatusNotFound}
	for path, expectedStatus := range expectations {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if response.StatusCode != expectedStatus {
			t.Errorf("GET %s: expected %d, got %d", path, expectedStatus, response.StatusCode)
		}
	}
}
