package mongodb

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"boogle-engine/internal/indexing"
	"boogle-engine/internal/models"
)

func booksOf(books ...models.IndexBookInput) indexing.NextBook {
	position := 0
	return func(context.Context) (models.IndexBookInput, bool, error) {
		if position >= len(books) {
			return models.IndexBookInput{}, false, nil
		}
		book := books[position]
		position++
		return book, true, nil
	}
}

func TestRebuildPublishesANewVersion(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)

	for _, bookID := range []models.BookID{1, 2} {
		if err := indexer.IndexBook(context.Background(), sampleInput(bookID, "old")); err != nil {
			t.Fatalf("book %d: unexpected error: %v", bookID, err)
		}
	}

	processed, err := indexer.Rebuild(context.Background(), booksOf(
		sampleInput(3, "fresh", "fresh"),
		sampleInput(4, "fresh"),
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if processed != 2 {
		t.Fatalf("expected 2 books processed, got %d", processed)
	}

	assertPointer(t, client, versionPointer{Current: FirstIndexVersion + 1})
	assertPostings(t, fetchPostings(t, client, "fresh"), []postingDocument{
		{BookID: 3, TF: 2},
		{BookID: 4, TF: 1},
	})
	assertPostings(t, fetchPostings(t, client, "old"), nil)
	if _, err := fetchExistingBook(t, client, 1); err == nil {
		t.Fatal("expected book 1 to be gone after rebuild, but it is still present")
	}
	if status := fetchBookStatus(t, client, 3); status != StatusPublished {
		t.Fatalf("expected rebuilt book published, got %q", status)
	}
	assertBookIndexesPresent(t, client)
	assertPostingIndexesPresent(t, client)
}

func TestRebuildStopsWhenTheStreamFails(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	if err := indexer.IndexBook(context.Background(), sampleInput(1, "kept")); err != nil {
		t.Fatalf("seed book: %v", err)
	}
	calls := 0
	next := func(context.Context) (models.IndexBookInput, bool, error) {
		calls++
		if calls == 2 {
			return models.IndexBookInput{}, false, errors.New("datalake read failed")
		}
		return sampleInput(9, "partial"), true, nil
	}

	if _, err := indexer.Rebuild(context.Background(), next); err == nil {
		t.Fatal("expected the failing stream to fail the rebuild")
	}

	assertPointer(t, client, versionPointer{Current: FirstIndexVersion})
	assertStoredVersions(t, client, []int{FirstIndexVersion})
	if _, err := fetchExistingBook(t, client, 1); err != nil {
		t.Fatalf("previous book disappeared after a failed rebuild: %v", err)
	}
	assertPostings(t, fetchPostings(t, client, "kept"), []postingDocument{{BookID: 1, TF: 1}})
	if _, err := fetchExistingBook(t, client, 9); err == nil {
		t.Fatal("a book of the failed rebuild is visible in the published datamart")
	}
}

func TestRebuildKeepsOnlyThePublishedAndPreviousVersions(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	if err := indexer.IndexBook(context.Background(), sampleInput(1, "first")); err != nil {
		t.Fatalf("seed book: %v", err)
	}

	for run := 1; run <= 3; run++ {
		if _, err := indexer.Rebuild(context.Background(), booksOf(sampleInput(8, "solitude"))); err != nil {
			t.Fatalf("run %d: unexpected error: %v", run, err)
		}
	}

	assertPointer(t, client, versionPointer{Current: FirstIndexVersion + 3})
	assertStoredVersions(t, client, []int{FirstIndexVersion + 2, FirstIndexVersion + 3})
}

func TestRebuildIsIdempotent(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	books := []models.IndexBookInput{
		sampleInput(21, "crusoe", "crusoe", "friday"),
		sampleInput(22, "friday"),
	}

	for run := 1; run <= 2; run++ {
		if _, err := indexer.Rebuild(context.Background(), booksOf(books...)); err != nil {
			t.Fatalf("run %d: unexpected error: %v", run, err)
		}
	}

	assertPostings(t, fetchPostings(t, client, "crusoe"), []postingDocument{{BookID: 21, TF: 2}})
	assertPostings(t, fetchPostings(t, client, "friday"), []postingDocument{
		{BookID: 21, TF: 1},
		{BookID: 22, TF: 1},
	})
}

func TestRebuildWithNoBooksClearsTheDatamart(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	if err := indexer.IndexBook(context.Background(), sampleInput(1, "stale", "stale")); err != nil {
		t.Fatalf("seed book: %v", err)
	}

	processed, err := indexer.Rebuild(context.Background(), booksOf())
	if err != nil {
		t.Fatalf("rebuild of an empty datalake: %v", err)
	}
	if processed != 0 {
		t.Fatalf("expected 0 books processed, got %d", processed)
	}

	if _, err := fetchExistingBook(t, client, 1); err == nil {
		t.Fatal("expected the stale book to be gone after the empty rebuild")
	}
	assertPostings(t, fetchPostings(t, client, "stale"), nil)
	assertBookIndexesPresent(t, client)
}

func TestIndexBookDuringRebuildReachesTheNewVersion(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	rebuilt := booksOf(sampleInput(3, "rebuilt"))
	concurrentUpdate := func(ctx context.Context) (models.IndexBookInput, bool, error) {
		if err := indexer.IndexBook(ctx, sampleInput(50, "arrived")); err != nil {
			return models.IndexBookInput{}, false, err
		}
		return rebuilt(ctx)
	}
	if err := indexer.IndexBook(context.Background(), sampleInput(1, "before")); err != nil {
		t.Fatalf("seed book: %v", err)
	}

	if _, err := indexer.Rebuild(context.Background(), concurrentUpdate); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertPostings(t, fetchPostings(t, client, "arrived"), []postingDocument{{BookID: 50, TF: 1}})
	assertPostings(t, fetchPostings(t, client, "rebuilt"), []postingDocument{{BookID: 3, TF: 1}})
	if status := fetchBookStatus(t, client, 50); status != StatusPublished {
		t.Fatalf("book indexed during the rebuild: expected status %q, got %q", StatusPublished, status)
	}
}

func fetchExistingBook(t *testing.T, client Client, bookID models.BookID) (bson.M, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var document bson.M
	err := publishedOf(t, client).books.FindOne(ctx, bson.D{{Key: "_id", Value: bookID}}).Decode(&document)
	return document, err
}

func assertPointer(t *testing.T, client Client, want versionPointer) {
	t.Helper()
	got, err := client.readVersionPointer(context.Background())
	if err != nil {
		t.Fatalf("read version pointer: %v", err)
	}
	if got != want {
		t.Fatalf("version pointer: expected %+v, got %+v", want, got)
	}
}

func assertStoredVersions(t *testing.T, client Client, want []int) {
	t.Helper()
	got, err := client.storedVersions(context.Background())
	if err != nil {
		t.Fatalf("list stored versions: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("stored index versions: expected %v, got %v", want, got)
	}
}

func assertBookIndexesPresent(t *testing.T, client Client) {
	t.Helper()
	if count := countIndexes(t, publishedOf(t, client).books); count != len(bookFilterIndexes) {
		t.Fatalf("expected %d book indexes, got %d", len(bookFilterIndexes), count)
	}
}

func assertPostingIndexesPresent(t *testing.T, client Client) {
	t.Helper()
	if count := countIndexes(t, publishedOf(t, client).postings); count != len(postingIndexes) {
		t.Fatalf("expected %d posting indexes, got %d", len(postingIndexes), count)
	}
}
