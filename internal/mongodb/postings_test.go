package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"boogle-engine/internal/models"
)

type postingDocument struct {
	Term   string        `bson:"term"`
	BookID models.BookID `bson:"book_id"`
	TF     int           `bson:"tf"`
}

func postingsForTerms(ctx context.Context, reader DatamartReader, terms []string) ([]postingDocument, error) {
	collections, err := reader.published(ctx)
	if err != nil {
		return nil, err
	}
	cursor, err := collections.postings.Find(ctx,
		bson.D{{Key: "term", Value: bson.D{{Key: "$in", Value: terms}}}},
		options.Find().SetSort(bson.D{{Key: "term", Value: 1}, {Key: "book_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	documents := []postingDocument{}
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, err
	}
	return documents, nil
}
