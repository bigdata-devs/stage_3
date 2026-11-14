package objectstore

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"boogle-engine/internal/models"
)

func (store Store) ListBookIDs(ctx context.Context) ([]models.BookID, error) {
	pages := s3.NewListObjectsV2Paginator(store.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(store.bucket),
		Prefix: aws.String(markerPrefix),
	})
	bookIDs := []models.BookID{}
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return []models.BookID{}, fmt.Errorf("list completion markers in bucket %s: %w", store.bucket, err)
		}
		bookIDs = append(bookIDs, markedBooks(page.Contents)...)
	}
	slices.Sort(bookIDs)
	return bookIDs, nil
}

func markedBooks(objects []types.Object) []models.BookID {
	bookIDs := []models.BookID{}
	for _, object := range objects {
		bookID, err := models.ParseBookID(strings.TrimPrefix(aws.ToString(object.Key), markerPrefix))
		if err == nil {
			bookIDs = append(bookIDs, bookID)
		}
	}
	return bookIDs
}
