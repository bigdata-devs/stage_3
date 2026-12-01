package memindex

import (
	"context"
	"errors"
	"testing"

	"boogle-engine/internal/models"
	"boogle-engine/internal/search"
)

func whaleIndex() *Index {
	return New(Snapshot{
		IndexVersion: 1,
		Books:        []models.BookMetadata{book(9, "Herman Melville", "en", 1851)},
		Terms:        []TermPostings{{Term: "whale", Postings: []Posting{{BookID: 9, Frequency: 7}}}},
	})
}

func liveSearch(t *testing.T, ctx context.Context, live *Live, term string) search.Page {
	t.Helper()
	page, err := live.Search(ctx, search.Query{Terms: []string{term}, Limit: 10})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	return page
}

func TestLiveRefusesToAnswerBeforeTheFirstVersion(t *testing.T) {
	live := NewLive()

	if _, loaded := live.Serving(); loaded {
		t.Fatal("a new live index says it serves a version")
	}
	if _, err := live.Search(context.Background(), search.Query{Terms: []string{"sea"}, Limit: 10}); !errors.Is(err, ErrNothingLoaded) {
		t.Errorf("Search = %v, want ErrNothingLoaded", err)
	}
	if _, _, err := live.PublishedBook(context.Background(), 1); !errors.Is(err, ErrNothingLoaded) {
		t.Errorf("PublishedBook = %v, want ErrNothingLoaded", err)
	}
	if _, err := live.DistinctFilterValues(context.Background()); !errors.Is(err, ErrNothingLoaded) {
		t.Errorf("DistinctFilterValues = %v, want ErrNothingLoaded", err)
	}
	if _, _, pinned := live.Pin(context.Background()); pinned {
		t.Error("Pin pinned a version although nothing is loaded")
	}
}

func TestLiveAnswersFromTheVersionSwappedInLast(t *testing.T) {
	live := NewLive()
	live.Swap(4, seededIndex())
	assertPage(t, liveSearch(t, context.Background(), live, "sea"), 2, []models.BookID{1, 4})

	live.Swap(5, whaleIndex())

	sequence, _ := live.Serving()
	if sequence != 5 {
		t.Errorf("serving sequence %d, want 5", sequence)
	}
	assertPage(t, liveSearch(t, context.Background(), live, "whale"), 1, []models.BookID{9})
	if _, found, _ := live.PublishedBook(context.Background(), 1); found {
		t.Error("book 1 of the previous version is still published")
	}
}

func TestAPinnedRequestKeepsItsVersionAcrossASwap(t *testing.T) {
	live := NewLive()
	live.Swap(4, seededIndex())
	ctx, sequence, pinned := live.Pin(context.Background())
	if !pinned || sequence != 4 {
		t.Fatalf("Pin = %d, %t, want 4, true", sequence, pinned)
	}

	live.Swap(5, whaleIndex())

	assertPage(t, liveSearch(t, ctx, live, "sea"), 2, []models.BookID{1, 4})
	if _, found, _ := live.PublishedBook(ctx, 1); !found {
		t.Error("the pinned request lost book 1 of its version")
	}
	filters, err := live.DistinctFilterValues(ctx)
	if err != nil || len(filters.Years) != 3 {
		t.Errorf("pinned filters = %+v, %v, want the three years of version 4", filters, err)
	}
	assertPage(t, liveSearch(t, context.Background(), live, "sea"), 0, []models.BookID{})
}
