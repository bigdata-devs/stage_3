package mongodb

import (
	"context"
	"fmt"
	"sort"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"boogle-engine/internal/models"
)

const postingWriteBatchSize = 1000

type BookIndexer struct {
	client Client
}

func NewBookIndexer(client Client) BookIndexer {
	return BookIndexer{client: client}
}

func (indexer BookIndexer) IndexBook(ctx context.Context, input models.IndexBookInput) error {
	pointer, err := indexer.client.readVersionPointer(ctx)
	if err != nil {
		return err
	}
	for _, version := range pointer.writableVersions() {
		if err := indexBookInto(ctx, indexer.client.collectionsAt(version), input); err != nil {
			return fmt.Errorf("index version %d: %w", version, err)
		}
	}
	return nil
}

func indexBookInto(ctx context.Context, collections versionCollections, input models.IndexBookInput) error {
	bookID := input.Metadata.BookID
	if err := writeMetadata(ctx, collections.books, input.Metadata, StatusPending); err != nil {
		return fmt.Errorf("mark book %d pending: %w", bookID, err)
	}
	if err := removeBookPostings(ctx, collections.postings, bookID); err != nil {
		return fmt.Errorf("drop previous postings of book %d: %w", bookID, err)
	}
	if err := writePostings(ctx, collections.postings, bookID, termFrequencies(input.Tokens)); err != nil {
		return fmt.Errorf("write postings for book %d: %w", bookID, err)
	}
	if err := publishMetadata(ctx, collections.books, bookID); err != nil {
		return fmt.Errorf("publish book %d: %w", bookID, err)
	}
	return nil
}

func writeMetadata(ctx context.Context, collection *mongo.Collection, metadata models.BookMetadata, status string) error {
	_, err := collection.ReplaceOne(ctx,
		bson.D{{Key: "_id", Value: metadata.BookID}},
		newBookDocument(metadata, status),
		options.Replace().SetUpsert(true))
	return err
}

func publishMetadata(ctx context.Context, collection *mongo.Collection, bookID models.BookID) error {
	_, err := collection.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: bookID}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: StatusPublished}}}})
	return err
}

func removeBookPostings(ctx context.Context, collection *mongo.Collection, bookID models.BookID) error {
	_, err := collection.DeleteMany(ctx, bson.D{{Key: "book_id", Value: bookID}})
	return err
}

func writePostings(ctx context.Context, collection *mongo.Collection, bookID models.BookID, frequencies map[string]int) error {
	terms := make([]string, 0, len(frequencies))
	for term := range frequencies {
		terms = append(terms, term)
	}
	sort.Strings(terms)
	for start := 0; start < len(terms); start += postingWriteBatchSize {
		end := min(start+postingWriteBatchSize, len(terms))
		operations := make([]mongo.WriteModel, 0, end-start)
		for _, term := range terms[start:end] {
			operations = append(operations, postingUpsert(term, bookID, frequencies[term]))
		}
		if _, err := collection.BulkWrite(ctx, operations, options.BulkWrite().SetOrdered(false)); err != nil {
			return err
		}
	}
	return nil
}

func postingUpsert(term string, bookID models.BookID, termFrequency int) *mongo.UpdateOneModel {
	return mongo.NewUpdateOneModel().
		SetFilter(bson.D{{Key: "term", Value: term}, {Key: "book_id", Value: bookID}}).
		SetUpdate(bson.D{{Key: "$set", Value: bson.D{{Key: "tf", Value: termFrequency}}}}).
		SetUpsert(true)
}

func termFrequencies(tokens []string) map[string]int {
	frequencies := make(map[string]int, len(tokens))
	for _, token := range tokens {
		frequencies[token]++
	}
	return frequencies
}
