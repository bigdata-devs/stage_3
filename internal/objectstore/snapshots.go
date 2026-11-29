package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"boogle-engine/internal/indexpublisher"
)

var _ indexpublisher.SnapshotStore = Store{}

// ErrSnapshotNotFound means the bucket has no object under a snapshot key.
var ErrSnapshotNotFound = errors.New("snapshot not found in the object store")

// PutSnapshot uploads the snapshot file at path under key (Design A, DECISIONS.md #25).
func (store Store) PutSnapshot(ctx context.Context, key string, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open snapshot file %s: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat snapshot file %s: %w", path, err)
	}
	_, err = store.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(store.bucket),
		Key:           aws.String(key),
		Body:          file,
		ContentLength: aws.Int64(info.Size()),
	})
	if err != nil {
		return fmt.Errorf("write %s to bucket %s: %w", key, store.bucket, err)
	}
	return nil
}

// OpenSnapshot streams the snapshot object under key; the caller closes it. A missing object
// fails with ErrSnapshotNotFound, any other failure with the store's error.
func (store Store) OpenSnapshot(ctx context.Context, key string) (io.ReadCloser, error) {
	output, err := store.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(store.bucket), Key: aws.String(key)})
	if isMissingObject(err) {
		return nil, fmt.Errorf("%w: %s in bucket %s", ErrSnapshotNotFound, key, store.bucket)
	}
	if err != nil {
		return nil, fmt.Errorf("read %s from bucket %s: %w", key, store.bucket, err)
	}
	return output.Body, nil
}

// DeleteSnapshot removes the snapshot object under key; deleting a missing object is not an error.
func (store Store) DeleteSnapshot(ctx context.Context, key string) error {
	_, err := store.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(store.bucket), Key: aws.String(key)})
	if err != nil {
		return fmt.Errorf("delete %s from bucket %s: %w", key, store.bucket, err)
	}
	return nil
}
