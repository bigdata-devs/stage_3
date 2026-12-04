package mongodb

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"boogle-engine/internal/models"
)

func liveClient(t testing.TB) Client {
	t.Helper()
	config := liveConfig(t)
	client, err := Connect(context.Background(), config, DefaultConnectTimeout)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(context.Background()); err != nil {
			t.Errorf("unexpected close error: %v", err)
		}
	})
	return client
}

func resetDatamart(t testing.TB, client Client) {
	t.Helper()
	name := client.Database().Name()
	if !strings.HasSuffix(name, "_test") {
		t.Fatalf("refusing to drop database %q: only databases ending in _test are dropped by tests", name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.Database().Drop(ctx); err != nil {
		t.Fatalf("drop database %s: %v", name, err)
	}
}

func publishedOf(t testing.TB, client Client) versionCollections {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	collections, err := client.publishedCollections(ctx)
	if err != nil {
		t.Fatalf("resolve published index version: %v", err)
	}
	return collections
}

func fetchPostings(t *testing.T, client Client, term string) []postingDocument {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	documents, err := postingsForTerms(ctx, NewDatamartReader(client), []string{term})
	if err != nil {
		t.Fatalf("fetch postings for %q: %v", term, err)
	}
	return documents
}

func fetchBookStatus(t *testing.T, client Client, bookID models.BookID) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var document struct {
		Status string `bson:"status"`
	}
	err := publishedOf(t, client).books.
		FindOne(ctx, bson.D{{Key: "_id", Value: bookID}}).Decode(&document)
	if err != nil {
		t.Fatalf("fetch book %d: %v", bookID, err)
	}
	return document.Status
}

func assertPostings(t *testing.T, got []postingDocument, want []postingDocument) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %d postings, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i].BookID != want[i].BookID || got[i].TF != want[i].TF {
			t.Fatalf("posting %d: expected %+v, got %+v", i, want[i], got[i])
		}
	}
}

func sampleInput(bookID models.BookID, tokens ...string) models.IndexBookInput {
	return models.IndexBookInput{
		Metadata: models.BookMetadata{
			BookID:          bookID,
			Title:           "Title of Book",
			Author:          "An Author",
			Language:        "en",
			PublicationYear: 1719,
			ReleaseYear:     1994,
		},
		Tokens: tokens,
	}
}

func TestIndexBookStoresTermFrequency(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	err := indexer.IndexBook(context.Background(), sampleInput(42, "island", "ship", "island", "island"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertPostings(t, fetchPostings(t, client, "island"), []postingDocument{{BookID: 42, TF: 3}})
	assertPostings(t, fetchPostings(t, client, "ship"), []postingDocument{{BookID: 42, TF: 1}})
}

func TestIndexBookIsIdempotent(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	input := sampleInput(7, "castaway", "castaway", "desert")

	for run := 1; run <= 3; run++ {
		if err := indexer.IndexBook(context.Background(), input); err != nil {
			t.Fatalf("run %d: unexpected error: %v", run, err)
		}
	}

	assertPostings(t, fetchPostings(t, client, "castaway"), []postingDocument{{BookID: 7, TF: 2}})
	assertPostings(t, fetchPostings(t, client, "desert"), []postingDocument{{BookID: 7, TF: 1}})
}

func TestIndexBookUpdatesTermFrequencyWithoutDuplicating(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	if err := indexer.IndexBook(context.Background(), sampleInput(5, "island", "island")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := indexer.IndexBook(context.Background(), sampleInput(5, "island", "island", "island", "island", "island")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertPostings(t, fetchPostings(t, client, "island"), []postingDocument{{BookID: 5, TF: 5}})
}

func TestIndexBookForgetsTermsTheNewVersionDrops(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	if err := indexer.IndexBook(context.Background(), sampleInput(4, "island", "island", "wreck")); err != nil {
		t.Fatalf("first version: unexpected error: %v", err)
	}
	if err := indexer.IndexBook(context.Background(), sampleInput(4, "island")); err != nil {
		t.Fatalf("second version: unexpected error: %v", err)
	}

	assertPostings(t, fetchPostings(t, client, "island"), []postingDocument{{BookID: 4, TF: 1}})
	assertPostings(t, fetchPostings(t, client, "wreck"), nil)
}

func TestIndexBookStoresOneDocumentPerTermAndBook(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	for _, bookID := range []models.BookID{1, 2} {
		if err := indexer.IndexBook(context.Background(), sampleInput(bookID, "island", "ship", "island")); err != nil {
			t.Fatalf("book %d: unexpected error: %v", bookID, err)
		}
	}

	count, err := publishedOf(t, client).postings.CountDocuments(context.Background(), bson.D{})
	if err != nil {
		t.Fatalf("count postings: %v", err)
	}
	if count != 4 {
		t.Fatalf("expected 4 posting documents (2 terms x 2 books), got %d", count)
	}
}

func TestIndexBookKeepsPostingsSortedAcrossBooks(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	for _, bookID := range []models.BookID{9, 3, 5} {
		if err := indexer.IndexBook(context.Background(), sampleInput(bookID, "island")); err != nil {
			t.Fatalf("book %d: unexpected error: %v", bookID, err)
		}
	}

	assertPostings(t, fetchPostings(t, client, "island"), []postingDocument{
		{BookID: 3, TF: 1},
		{BookID: 5, TF: 1},
		{BookID: 9, TF: 1},
	})
}

func TestIndexBookIsConcurrencySafeForSameBook(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	if err := client.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("ensure the unique posting index a worker creates on start: %v", err)
	}
	indexer := NewBookIndexer(client)
	input := sampleInput(30, "gale", "gale", "shore")

	const workers = 8
	errs := make(chan error, workers)
	for worker := 0; worker < workers; worker++ {
		go func() {
			errs <- indexer.IndexBook(context.Background(), input)
		}()
	}
	for worker := 0; worker < workers; worker++ {
		if err := <-errs; err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	assertPostings(t, fetchPostings(t, client, "gale"), []postingDocument{{BookID: 30, TF: 2}})
	if status := fetchBookStatus(t, client, 30); status != StatusPublished {
		t.Fatalf("expected status %q, got %q", StatusPublished, status)
	}
}

func TestIndexBookPublishesMetadata(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	if err := indexer.IndexBook(context.Background(), sampleInput(11, "solitude")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if status := fetchBookStatus(t, client, 11); status != StatusPublished {
		t.Fatalf("expected status %q, got %q", StatusPublished, status)
	}
}

func TestIndexBookWithholdsUnpublishedBookFromReaders(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	if err := indexer.IndexBook(context.Background(), sampleInput(13, "rescue")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	count, err := countPublishedBooks(t, client)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 published book, got %d", count)
	}
}

func countPublishedBooks(t *testing.T, client Client) (int64, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return publishedOf(t, client).books.
		CountDocuments(ctx, bson.D{{Key: "status", Value: StatusPublished}})
}
