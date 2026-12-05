package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"

	"boogle-engine/internal/models"
)

// BookPostingCounter counts the postings of one book in the published index version, the check
// the reconciliation uses to find a book indexed twice or only in part (DECISIONS.md #28).
type BookPostingCounter struct {
	client Client
}

// NewBookPostingCounter returns the posting counter of client's database.
func NewBookPostingCounter(client Client) BookPostingCounter {
	return BookPostingCounter{client: client}
}

// CountBookPostings returns how many postings of bookID the published index version holds.
func (counter BookPostingCounter) CountBookPostings(ctx context.Context, bookID models.BookID) (int, error) {
	collections, err := counter.client.publishedCollections(ctx)
	if err != nil {
		return 0, err
	}
	count, err := collections.postings.CountDocuments(ctx, bson.D{{Key: "book_id", Value: bookID}})
	if err != nil {
		return 0, fmt.Errorf("count postings of book %d in %s: %w", bookID, collections.postings.Name(), err)
	}
	return int(count), nil
}
