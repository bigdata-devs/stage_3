// Package objectstore keeps the datalake in an S3 bucket shared by every node, so a book stored by
// an ingestion worker can be read by an indexing worker on another machine (DECISIONS.md #14).
//
// Each book is three objects, written in this order: books/<id>/body.txt, books/<id>/header.txt
// and the completion marker complete/<id>, a JSON document with the SHA-256 and size of both
// parts. A book exists only once its marker exists, and every read is checked against it.
package objectstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"

	"boogle-engine/internal/models"
)

const (
	booksPrefix  = "books/"
	markerPrefix = "complete/"
)

// Store is the S3 datalake. It implements the same ports as the local datalake.
type Store struct {
	client *s3.Client
	bucket string
}

// New builds a Store from config without contacting the server; CheckBucket does that.
func New(config Config) (Store, error) {
	if err := config.validate(); err != nil {
		return Store{}, err
	}
	client := s3.New(s3.Options{
		BaseEndpoint:               aws.String(config.Endpoint),
		Region:                     config.Region,
		Credentials:                credentials.NewStaticCredentialsProvider(config.AccessKey, config.SecretKey, ""),
		UsePathStyle:               true,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return Store{client: client, bucket: config.Bucket}, nil
}

// CheckBucket fails when the bucket cannot be reached with the configured credentials.
func (store Store) CheckBucket(ctx context.Context) error {
	if _, err := store.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(store.bucket)}); err != nil {
		return fmt.Errorf("reach bucket %s: %w", store.bucket, err)
	}
	return nil
}

// Describe names the bucket for logs.
func (store Store) Describe() string {
	return "s3://" + store.bucket
}

func (store Store) Store(ctx context.Context, book models.Book) (models.StoredBook, error) {
	marker, err := markerFor(book).encode()
	if err != nil {
		return models.StoredBook{}, err
	}
	if err := store.put(ctx, bodyKey(book.ID), []byte(book.Body)); err != nil {
		return models.StoredBook{}, err
	}
	if err := store.put(ctx, headerKey(book.ID), []byte(book.Header)); err != nil {
		return models.StoredBook{}, err
	}
	if err := store.put(ctx, markerKey(book.ID), marker); err != nil {
		return models.StoredBook{}, err
	}
	return store.storedBook(book.ID), nil
}

func (store Store) Locate(ctx context.Context, bookID models.BookID) (models.StoredBook, error) {
	_, err := store.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(store.bucket), Key: aws.String(markerKey(bookID))})
	if err != nil {
		return models.StoredBook{}, store.translate(bookID, markerKey(bookID), err)
	}
	return store.storedBook(bookID), nil
}

func (store Store) ReadBook(ctx context.Context, bookID models.BookID) (models.Book, error) {
	encodedMarker, err := store.get(ctx, bookID, markerKey(bookID))
	if err != nil {
		return models.Book{}, err
	}
	marker, err := decodeMarker(bookID, encodedMarker)
	if err != nil {
		return models.Book{}, err
	}
	book, err := store.readParts(ctx, bookID)
	if err != nil {
		return models.Book{}, err
	}
	return book, marker.verify(book)
}

func (store Store) readParts(ctx context.Context, bookID models.BookID) (models.Book, error) {
	header, err := store.get(ctx, bookID, headerKey(bookID))
	if err != nil {
		return models.Book{}, err
	}
	body, err := store.get(ctx, bookID, bodyKey(bookID))
	if err != nil {
		return models.Book{}, err
	}
	return models.Book{ID: bookID, Header: string(header), Body: string(body)}, nil
}

func (store Store) put(ctx context.Context, key string, content []byte) error {
	_, err := store.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(store.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(content),
		ContentLength: aws.Int64(int64(len(content))),
	})
	if err != nil {
		return fmt.Errorf("write %s to bucket %s: %w", key, store.bucket, err)
	}
	return nil
}

func (store Store) get(ctx context.Context, bookID models.BookID, key string) ([]byte, error) {
	output, err := store.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(store.bucket), Key: aws.String(key)})
	if err != nil {
		return nil, store.translate(bookID, key, err)
	}
	defer output.Body.Close()
	content, err := io.ReadAll(output.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s from bucket %s: %w", key, store.bucket, err)
	}
	return content, nil
}

func (store Store) translate(bookID models.BookID, key string, err error) error {
	if isMissingObject(err) {
		return fmt.Errorf("%w: book %d has no %s in bucket %s", models.ErrBookNotFound, bookID, key, store.bucket)
	}
	return fmt.Errorf("read %s from bucket %s: %w", key, store.bucket, err)
}

func (store Store) storedBook(bookID models.BookID) models.StoredBook {
	return models.StoredBook{ID: bookID, Location: store.Describe() + "/" + booksPrefix + bookID.String() + "/"}
}

func isMissingObject(err error) bool {
	var apiError smithy.APIError
	if !errors.As(err, &apiError) {
		return false
	}
	return apiError.ErrorCode() == "NoSuchKey" || apiError.ErrorCode() == "NotFound"
}

func bodyKey(bookID models.BookID) string {
	return booksPrefix + bookID.String() + "/body.txt"
}

func headerKey(bookID models.BookID) string {
	return booksPrefix + bookID.String() + "/header.txt"
}

func markerKey(bookID models.BookID) string {
	return markerPrefix + bookID.String()
}
