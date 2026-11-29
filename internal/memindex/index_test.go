package memindex

import (
	"context"
	"errors"
	"slices"
	"testing"

	"boogle-engine/internal/models"
	"boogle-engine/internal/search"
)

func seededIndex() *Index {
	return New(Snapshot{
		IndexVersion: 3,
		Books: []models.BookMetadata{
			book(1, "Jane Austen", "en", 1813),
			book(2, "jane austin", "en,fr", 1850),
			book(4, "Herman Melville", "en", 1851),
		},
		Terms: []TermPostings{
			{Term: "adventure", Postings: []Posting{{BookID: 1, Frequency: 2}, {BookID: 2, Frequency: 5}, {BookID: 3, Frequency: 1}}},
			{Term: "castaway", Postings: []Posting{{BookID: 3, Frequency: 2}}},
			{Term: "island", Postings: []Posting{{BookID: 1, Frequency: 1}}},
			{Term: "map", Postings: []Posting{{BookID: 2, Frequency: 1}}},
			{Term: "sea", Postings: []Posting{{BookID: 1, Frequency: 1}, {BookID: 4, Frequency: 1}}},
			{Term: "whale", Postings: []Posting{{BookID: 4, Frequency: 1}}},
		},
	})
}

func book(bookID models.BookID, author, language string, year int) models.BookMetadata {
	return models.BookMetadata{BookID: bookID, Title: "Book", Author: author, Language: language, PublicationYear: year, ReleaseYear: 1994}
}

func searchFor(t *testing.T, index *Index, query search.Query) search.Page {
	t.Helper()
	if query.Limit == 0 {
		query.Limit = 10
	}
	page, err := index.Search(context.Background(), query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return page
}

func assertPage(t *testing.T, page search.Page, wantTotal int, wantIDs []models.BookID) {
	t.Helper()
	if page.Books == nil {
		t.Fatal("expected a book list, got nil")
	}
	gotIDs := []models.BookID{}
	for _, found := range page.Books {
		gotIDs = append(gotIDs, found.BookID)
	}
	if page.Total != wantTotal || !slices.Equal(gotIDs, wantIDs) {
		t.Fatalf("got total %d and books %v, want total %d and books %v", page.Total, gotIDs, wantTotal, wantIDs)
	}
}

func TestSearchRanksByTermFrequency(t *testing.T) {
	assertPage(t, searchFor(t, seededIndex(), search.Query{Terms: []string{"adventure"}}), 2, []models.BookID{2, 1})
}

func TestSearchBreaksRelevanceTiesByBookID(t *testing.T) {
	assertPage(t, searchFor(t, seededIndex(), search.Query{Terms: []string{"sea"}}), 2, []models.BookID{1, 4})
}

func TestSearchPaginatesWithoutChangingTotal(t *testing.T) {
	index := seededIndex()
	pages := []struct {
		offset int
		limit  int
		want   []models.BookID
	}{
		{offset: 0, limit: 1, want: []models.BookID{2}},
		{offset: 1, limit: 1, want: []models.BookID{1}},
		{offset: 5, limit: 10, want: []models.BookID{}},
	}
	for _, page := range pages {
		query := search.Query{Terms: []string{"adventure"}, Offset: page.offset, Limit: page.limit}
		assertPage(t, searchFor(t, index, query), 2, page.want)
	}
}

func TestSearchLeavesOutBooksTheSnapshotDoesNotPublish(t *testing.T) {
	index := seededIndex()
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"castaway"}}), 0, []models.BookID{})
	if _, found, _ := index.PublishedBook(context.Background(), 3); found {
		t.Fatal("book 3 is not in the snapshot's books, so it must not be found")
	}
}

func TestSearchFiltersByLanguageList(t *testing.T) {
	index := seededIndex()
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Language: "fr"}}),
		1, []models.BookID{2})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Language: "en"}}),
		2, []models.BookID{2, 1})
}

func TestSearchFiltersByAuthorIgnoringCaseAndSubstring(t *testing.T) {
	index := seededIndex()
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Author: "AUSTEN"}}),
		1, []models.BookID{1})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Author: "ane"}}),
		2, []models.BookID{2, 1})
}

func TestAuthorFilterLowercasesStoredNamesOnlyInASCIILikeTheDatamart(t *testing.T) {
	index := New(Snapshot{
		Books: []models.BookMetadata{book(10, "ÉMILE ZOLA", "fr", 1885)},
		Terms: []TermPostings{{Term: "mine", Postings: []Posting{{BookID: 10, Frequency: 3}}}},
	})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"mine"}, Filters: search.Filters{Author: "zola"}}),
		1, []models.BookID{10})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"mine"}, Filters: search.Filters{Author: "émile"}}),
		0, []models.BookID{})
}

func TestSearchFiltersByExactYear(t *testing.T) {
	index := seededIndex()
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Year: 1850}}),
		1, []models.BookID{2})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Year: 1999}}),
		0, []models.BookID{})
}

func TestSearchCombinesFiltersAsConjunction(t *testing.T) {
	index := seededIndex()
	french := search.Filters{Author: "ane", Language: "fr", Year: 1850}
	english := search.Filters{Author: "ane", Language: "en", Year: 1813}
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: french}), 1, []models.BookID{2})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}, Filters: english}), 1, []models.BookID{1})
}

func TestSearchRequiresEveryTerm(t *testing.T) {
	index := seededIndex()
	cases := []struct {
		name      string
		terms     []string
		wantTotal int
		wantIDs   []models.BookID
	}{
		{name: "two terms shared by one book", terms: []string{"adventure", "island"}, wantTotal: 1, wantIDs: []models.BookID{1}},
		{name: "term order does not matter", terms: []string{"island", "adventure"}, wantTotal: 1, wantIDs: []models.BookID{1}},
		{name: "a term only another book has", terms: []string{"whale", "sea"}, wantTotal: 1, wantIDs: []models.BookID{4}},
		{name: "three terms", terms: []string{"adventure", "island", "sea"}, wantTotal: 1, wantIDs: []models.BookID{1}},
		{name: "terms no single book shares", terms: []string{"adventure", "whale"}, wantTotal: 0, wantIDs: []models.BookID{}},
		{name: "a term the index lacks", terms: []string{"adventure", "zzzz"}, wantTotal: 0, wantIDs: []models.BookID{}},
		{name: "repeated term counts once", terms: []string{"adventure", "adventure"}, wantTotal: 2, wantIDs: []models.BookID{2, 1}},
		{name: "unpublished book stays hidden", terms: []string{"adventure", "castaway"}, wantTotal: 0, wantIDs: []models.BookID{}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertPage(t, searchFor(t, index, search.Query{Terms: testCase.terms}), testCase.wantTotal, testCase.wantIDs)
		})
	}
}

func TestSearchRanksMultiTermMatchesBySummedFrequency(t *testing.T) {
	index := New(Snapshot{
		Books: []models.BookMetadata{book(5, "Jules Verne", "fr", 1870), book(6, "Jules Verne", "fr", 1872), book(7, "Jules Verne", "fr", 1874)},
		Terms: []TermPostings{
			{Term: "ship", Postings: []Posting{{BookID: 5, Frequency: 1}, {BookID: 6, Frequency: 5}, {BookID: 7, Frequency: 5}}},
			{Term: "storm", Postings: []Posting{{BookID: 5, Frequency: 4}, {BookID: 6, Frequency: 1}, {BookID: 7, Frequency: 1}}},
		},
	})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"storm", "ship"}}), 3, []models.BookID{6, 7, 5})
}

func TestSearchRejectsInvalidQueries(t *testing.T) {
	cases := []struct {
		name  string
		query search.Query
	}{
		{name: "no terms", query: search.Query{Limit: 10}},
		{name: "empty term among terms", query: search.Query{Terms: []string{"adventure", ""}, Limit: 10}},
		{name: "negative offset", query: search.Query{Terms: []string{"adventure"}, Offset: -1, Limit: 10}},
		{name: "zero limit", query: search.Query{Terms: []string{"adventure"}}},
		{name: "negative year", query: search.Query{Terms: []string{"adventure"}, Filters: search.Filters{Year: -1}, Limit: 10}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := seededIndex().Search(context.Background(), testCase.query); !errors.Is(err, ErrInvalidSearch) {
				t.Fatalf("expected ErrInvalidSearch, got %v", err)
			}
		})
	}
}

func TestPublishedBookReturnsTheSnapshotMetadata(t *testing.T) {
	found, ok, err := seededIndex().PublishedBook(context.Background(), 2)
	if err != nil || !ok {
		t.Fatalf("PublishedBook(2) = %v, %v; want the book", ok, err)
	}
	if found != book(2, "jane austin", "en,fr", 1850) {
		t.Fatalf("PublishedBook(2) = %+v", found)
	}
}

func TestDistinctFilterValuesListsEveryStoredValueOnce(t *testing.T) {
	values, err := seededIndex().DistinctFilterValues(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(values.LanguageLists, []string{"en", "en,fr"}) || !slices.Equal(values.Years, []int{1813, 1850, 1851}) {
		t.Fatalf("got languages %v and years %v", values.LanguageLists, values.Years)
	}
}

func TestEmptySnapshotAnswersWithEmptyLists(t *testing.T) {
	index := New(Snapshot{})
	assertPage(t, searchFor(t, index, search.Query{Terms: []string{"adventure"}}), 0, []models.BookID{})
	values, _ := index.DistinctFilterValues(context.Background())
	if values.LanguageLists == nil || values.Years == nil {
		t.Fatal("filter values of an empty index must be empty lists, not nil")
	}
}

func TestIndexCountsWhatItHolds(t *testing.T) {
	index := seededIndex()
	if index.Version() != 3 || index.BookCount() != 3 || index.TermCount() != 5 || index.PostingCount() != 7 {
		t.Fatalf("version %d, books %d, terms %d, postings %d; want 3, 3, 5, 7",
			index.Version(), index.BookCount(), index.TermCount(), index.PostingCount())
	}
}
