package mongodb

import (
	"context"
	"slices"
	"testing"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
	"boogle-engine/internal/search"
)

func TestExportPublishedSnapshotLeavesOutPendingBooks(t *testing.T) {
	reader := seededReader(t)

	snapshot, err := reader.ExportPublishedSnapshot(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	version, _ := reader.client.PublishedVersion(context.Background())
	if snapshot.IndexVersion != version {
		t.Fatalf("snapshot version %d, published version %d", snapshot.IndexVersion, version)
	}
	bookIDs := []models.BookID{}
	for _, book := range snapshot.Books {
		bookIDs = append(bookIDs, book.BookID)
	}
	if !slices.Equal(bookIDs, []models.BookID{1, 2, 4}) {
		t.Fatalf("exported books %v, want the published 1, 2 and 4", bookIDs)
	}
	for _, term := range snapshot.Terms {
		if term.Term == "castaway" {
			t.Fatal("the postings of pending book 3 must not be exported")
		}
	}
}

func TestExportPublishedSnapshotGroupsPostingsByTermInOrder(t *testing.T) {
	snapshot, err := seededReader(t).ExportPublishedSnapshot(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	terms := []string{}
	for _, term := range snapshot.Terms {
		terms = append(terms, term.Term)
	}
	if !slices.Equal(terms, []string{"adventure", "island", "map", "sea", "whale"}) {
		t.Fatalf("exported terms %v", terms)
	}
	adventure := snapshot.Terms[0].Postings
	want := []memindex.Posting{{BookID: 1, Frequency: 2}, {BookID: 2, Frequency: 5}}
	if !slices.Equal(adventure, want) {
		t.Fatalf("postings of adventure %v, want %v", adventure, want)
	}
}

func TestExportedSnapshotAnswersLikeTheDatamart(t *testing.T) {
	reader := seededReader(t)
	snapshot, err := reader.ExportPublishedSnapshot(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	index := memindex.New(snapshot)
	for _, request := range equivalenceRequests() {
		want, err := reader.SearchBooks(context.Background(), request)
		if err != nil {
			t.Fatalf("datamart %+v: %v", request, err)
		}
		got, err := index.Search(context.Background(), queryOf(request))
		if err != nil {
			t.Fatalf("memory index %+v: %v", request, err)
		}
		if got.Total != want.Total || !slices.Equal(got.Books, want.Books) {
			t.Errorf("%+v: memory index %d %v, datamart %d %v", request, got.Total, got.Books, want.Total, want.Books)
		}
	}
	assertSameCatalog(t, reader, index)
}

func equivalenceRequests() []SearchRequest {
	return []SearchRequest{
		{Terms: []string{"adventure"}, Limit: 10},
		{Terms: []string{"sea"}, Limit: 10},
		{Terms: []string{"adventure", "island"}, Limit: 10},
		{Terms: []string{"adventure", "castaway"}, Limit: 10},
		{Terms: []string{"zzzz"}, Limit: 10},
		{Terms: []string{"adventure"}, Offset: 1, Limit: 1},
		{Terms: []string{"adventure"}, Language: "fr", Limit: 10},
		{Terms: []string{"adventure"}, Author: "AUSTEN", Limit: 10},
		{Terms: []string{"adventure"}, Author: "ane", Year: 1813, Limit: 10},
	}
}

func queryOf(request SearchRequest) search.Query {
	return search.Query{
		Terms:   request.Terms,
		Filters: search.Filters{Author: request.Author, Language: request.Language, Year: request.Year},
		Offset:  request.Offset,
		Limit:   request.Limit,
	}
}

func assertSameCatalog(t *testing.T, reader DatamartReader, index *memindex.Index) {
	t.Helper()
	want, err := reader.DistinctFilterValues(context.Background())
	if err != nil {
		t.Fatalf("datamart filter values: %v", err)
	}
	got, _ := index.DistinctFilterValues(context.Background())
	slices.Sort(want.LanguageLists)
	slices.Sort(want.Years)
	if !slices.Equal(got.LanguageLists, want.LanguageLists) || !slices.Equal(got.Years, want.Years) {
		t.Errorf("memory index filter values %+v, datamart %+v", got, want)
	}
	for _, bookID := range []models.BookID{1, 2, 3, 4} {
		wantBook, wantFound, _ := reader.PublishedBook(context.Background(), bookID)
		gotBook, gotFound, _ := index.PublishedBook(context.Background(), bookID)
		if gotFound != wantFound || gotBook != wantBook {
			t.Errorf("book %d: memory index %v %+v, datamart %v %+v", bookID, gotFound, gotBook, wantFound, wantBook)
		}
	}
}
