package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
)

type exportedPosting struct {
	Term   string        `bson:"term"`
	BookID models.BookID `bson:"book_id"`
	TF     int           `bson:"tf"`
}

// ExportPublishedSnapshot reads the published index version whole, for Design A (DECISIONS.md #25):
// the books whose status is published, sorted by ID, and the postings of those books grouped by
// term in ascending order. Every read runs in one snapshot session (DECISIONS.md #26), so the
// version pointer, the books and the postings are one committed state of the datamart even while
// books are being indexed. Snapshot reads need a replica set, and MongoDB keeps a snapshot for five
// minutes by default, which bounds how long an export may take.
func (reader DatamartReader) ExportPublishedSnapshot(ctx context.Context) (memindex.Snapshot, error) {
	session, err := reader.client.connection.StartSession(options.Session().SetSnapshot(true))
	if err != nil {
		return memindex.Snapshot{}, fmt.Errorf("start a snapshot session on %s: %w", reader.client.Describe(), err)
	}
	defer session.EndSession(context.WithoutCancel(ctx))
	return reader.exportFrom(mongo.NewSessionContext(ctx, session))
}

func (reader DatamartReader) exportFrom(ctx context.Context) (memindex.Snapshot, error) {
	version, err := reader.client.PublishedVersion(ctx)
	if err != nil {
		return memindex.Snapshot{}, err
	}
	collections := reader.client.collectionsAt(version)
	books, err := publishedBooks(ctx, collections.books)
	if err != nil {
		return memindex.Snapshot{}, err
	}
	terms, err := termPostings(ctx, collections.postings, bookIDSet(books))
	if err != nil {
		return memindex.Snapshot{}, err
	}
	return memindex.Snapshot{IndexVersion: version, Books: books, Terms: terms}, nil
}

func publishedBooks(ctx context.Context, collection *mongo.Collection) ([]models.BookMetadata, error) {
	cursor, err := collection.Find(ctx, bson.D{{Key: "status", Value: StatusPublished}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("read the published books of %s: %w", collection.Name(), err)
	}
	var documents []bookDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, fmt.Errorf("decode the published books of %s: %w", collection.Name(), err)
	}
	return metadataOf(documents), nil
}

func bookIDSet(books []models.BookMetadata) map[models.BookID]bool {
	set := make(map[models.BookID]bool, len(books))
	for _, book := range books {
		set[book.BookID] = true
	}
	return set
}

func termPostings(ctx context.Context, collection *mongo.Collection, published map[models.BookID]bool) ([]memindex.TermPostings, error) {
	cursor, err := collection.Find(ctx, bson.D{}, postingsInTermOrder())
	if err != nil {
		return nil, fmt.Errorf("read the postings of %s: %w", collection.Name(), err)
	}
	defer cursor.Close(ctx)
	grouped := termGrouper{terms: []memindex.TermPostings{}}
	for cursor.Next(ctx) {
		var posting exportedPosting
		if err := cursor.Decode(&posting); err != nil {
			return nil, fmt.Errorf("decode a posting of %s: %w", collection.Name(), err)
		}
		if published[posting.BookID] {
			grouped.add(posting)
		}
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("read the postings of %s: %w", collection.Name(), err)
	}
	return grouped.terms, nil
}

func postingsInTermOrder() *options.FindOptionsBuilder {
	return options.Find().
		SetSort(bson.D{{Key: "term", Value: 1}, {Key: "book_id", Value: 1}}).
		SetProjection(bson.D{{Key: "_id", Value: 0}, {Key: "term", Value: 1}, {Key: "book_id", Value: 1}, {Key: "tf", Value: 1}})
}

type termGrouper struct {
	terms []memindex.TermPostings
}

func (grouper *termGrouper) add(posting exportedPosting) {
	entry := memindex.Posting{BookID: posting.BookID, Frequency: posting.TF}
	last := len(grouper.terms) - 1
	if last >= 0 && grouper.terms[last].Term == posting.Term {
		grouper.terms[last].Postings = append(grouper.terms[last].Postings, entry)
		return
	}
	grouper.terms = append(grouper.terms, memindex.TermPostings{Term: posting.Term, Postings: []memindex.Posting{entry}})
}
