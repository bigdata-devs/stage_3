package mongodb

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// IndexVersionsCollection holds the version pointer: the one document that names the published
// index version and, while a rebuild runs, the version being built.
const IndexVersionsCollection = "index_versions"

// FirstIndexVersion is the version a fresh datamart publishes.
const FirstIndexVersion = 1

const (
	booksCollectionPrefix    = "books_v"
	postingsCollectionPrefix = "postings_v"
	versionPointerID         = "current"
)

// BooksCollectionFor names the book metadata collection of one index version.
func BooksCollectionFor(version int) string {
	return booksCollectionPrefix + strconv.Itoa(version)
}

// PostingsCollectionFor names the postings collection of one index version.
func PostingsCollectionFor(version int) string {
	return postingsCollectionPrefix + strconv.Itoa(version)
}

type versionPointer struct {
	Current  int `bson:"current"`
	Building int `bson:"building,omitempty"`
}

func (pointer versionPointer) writableVersions() []int {
	if pointer.Building == 0 {
		return []int{pointer.Current}
	}
	return []int{pointer.Current, pointer.Building}
}

type versionCollections struct {
	books    *mongo.Collection
	postings *mongo.Collection
}

func (client Client) collectionsAt(version int) versionCollections {
	return versionCollections{
		books:    client.database.Collection(BooksCollectionFor(version)),
		postings: client.database.Collection(PostingsCollectionFor(version)),
	}
}

func (client Client) versions() *mongo.Collection {
	return client.database.Collection(IndexVersionsCollection)
}

func (client Client) readVersionPointer(ctx context.Context) (versionPointer, error) {
	var pointer versionPointer
	err := client.versions().FindOne(ctx, bson.D{{Key: "_id", Value: versionPointerID}}).Decode(&pointer)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return versionPointer{Current: FirstIndexVersion}, nil
	}
	if err != nil {
		return versionPointer{}, fmt.Errorf("read index version pointer: %w", err)
	}
	return pointer, nil
}

// PublishedVersion returns the index version readers see now.
func (client Client) PublishedVersion(ctx context.Context) (int, error) {
	pointer, err := client.readVersionPointer(ctx)
	return pointer.Current, err
}

// CheckPublishedIndex proves this client can serve the published index: it reads the version
// pointer and one document of both collections of that version. An empty version passes, since
// searching it is valid; the returned version is the one a search would read.
func (client Client) CheckPublishedIndex(ctx context.Context) (int, error) {
	collections, err := client.publishedCollections(ctx)
	if err != nil {
		return 0, err
	}
	version, _ := versionOf(collections.books.Name())
	for _, collection := range []*mongo.Collection{collections.books, collections.postings} {
		err := collection.FindOne(ctx, bson.D{}, options.FindOne().SetProjection(bson.D{{Key: "_id", Value: 1}})).Err()
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return version, fmt.Errorf("read %s: %w", collection.Name(), err)
		}
	}
	return version, nil
}

func (client Client) publishedCollections(ctx context.Context) (versionCollections, error) {
	pointer, err := client.readVersionPointer(ctx)
	if err != nil {
		return versionCollections{}, err
	}
	return client.collectionsAt(pointer.Current), nil
}

func (client Client) ensureVersionPointer(ctx context.Context) (versionPointer, error) {
	_, err := client.versions().UpdateOne(ctx,
		bson.D{{Key: "_id", Value: versionPointerID}},
		bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "current", Value: FirstIndexVersion}}}},
		options.UpdateOne().SetUpsert(true))
	if err != nil {
		return versionPointer{}, fmt.Errorf("create index version pointer: %w", err)
	}
	return client.readVersionPointer(ctx)
}

func (client Client) setVersionPointer(ctx context.Context, update bson.D) error {
	result, err := client.versions().UpdateOne(ctx, bson.D{{Key: "_id", Value: versionPointerID}}, update)
	if err != nil {
		return fmt.Errorf("move index version pointer: %w", err)
	}
	if result.MatchedCount == 0 {
		return errors.New("move index version pointer: the pointer does not exist")
	}
	return nil
}

func (client Client) startBuilding(ctx context.Context, version int) error {
	return client.setVersionPointer(ctx, bson.D{{Key: "$set", Value: bson.D{{Key: "building", Value: version}}}})
}

func (client Client) publishVersion(ctx context.Context, version int) error {
	return client.setVersionPointer(ctx, bson.D{
		{Key: "$set", Value: bson.D{{Key: "current", Value: version}}},
		{Key: "$unset", Value: bson.D{{Key: "building", Value: ""}}},
	})
}

func (client Client) abandonBuilding(ctx context.Context) error {
	return client.setVersionPointer(ctx, bson.D{{Key: "$unset", Value: bson.D{{Key: "building", Value: ""}}}})
}

func (client Client) storedVersions(ctx context.Context) ([]int, error) {
	names, err := client.database.ListCollectionNames(ctx, bson.D{})
	if err != nil {
		return nil, fmt.Errorf("list datamart collections: %w", err)
	}
	versions := []int{}
	for _, name := range names {
		if version, ok := versionOf(name); ok {
			versions = append(versions, version)
		}
	}
	slices.Sort(versions)
	return slices.Compact(versions), nil
}

func versionOf(collectionName string) (int, bool) {
	for _, prefix := range []string{booksCollectionPrefix, postingsCollectionPrefix} {
		digits, found := strings.CutPrefix(collectionName, prefix)
		if !found {
			continue
		}
		version, err := strconv.Atoi(digits)
		return version, err == nil && version > 0
	}
	return 0, false
}

func (client Client) dropVersion(ctx context.Context, version int) error {
	collections := client.collectionsAt(version)
	for _, collection := range []*mongo.Collection{collections.books, collections.postings} {
		if err := collection.Drop(ctx); err != nil {
			return fmt.Errorf("drop %s: %w", collection.Name(), err)
		}
	}
	return nil
}
