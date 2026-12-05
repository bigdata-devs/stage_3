package mongodb

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"boogle-engine/internal/models"
)

func TestCountBookPostingsCountsOnlyThatBook(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	indexer := NewBookIndexer(client)
	for _, input := range []struct {
		bookID models.BookID
		tokens []string
	}{{5, []string{"island", "ship", "island", "wreck"}}, {6, []string{"island"}}} {
		if err := indexer.IndexBook(context.Background(), sampleInput(input.bookID, input.tokens...)); err != nil {
			t.Fatalf("index book %d: %v", input.bookID, err)
		}
	}
	counter := NewBookPostingCounter(client)

	for bookID, want := range map[models.BookID]int{5: 3, 6: 1, 7: 0} {
		got, err := counter.CountBookPostings(context.Background(), bookID)
		if err != nil || got != want {
			t.Fatalf("CountBookPostings(%d) = %d, %v; want %d", bookID, got, err, want)
		}
	}
}

func TestCountBookPostingsSeesAPostingWrittenTwice(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	if err := NewBookIndexer(client).IndexBook(context.Background(), sampleInput(5, "island", "ship")); err != nil {
		t.Fatal(err)
	}
	postings := publishedOf(t, client).postings
	if err := postings.Indexes().DropAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := postings.InsertOne(context.Background(), bson.D{{Key: "term", Value: "island"}, {Key: "book_id", Value: 5},
		{Key: "tf", Value: 1}}); err != nil {
		t.Fatal(err)
	}

	got, err := NewBookPostingCounter(client).CountBookPostings(context.Background(), 5)

	if err != nil || got != 3 {
		t.Fatalf("CountBookPostings = %d, %v; want 3 once a posting is written twice", got, err)
	}
}
