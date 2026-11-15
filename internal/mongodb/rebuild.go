package mongodb

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"boogle-engine/internal/indexing"
)

const discardTimeout = 30 * time.Second

func (indexer BookIndexer) Rebuild(ctx context.Context, next indexing.NextBook) (int, error) {
	previous, target, err := indexer.prepareVersion(ctx)
	if err != nil {
		return 0, err
	}
	processed, err := fillVersion(ctx, indexer.client.collectionsAt(target), next)
	if err != nil {
		indexer.discardVersion(target)
		return 0, err
	}
	if err := indexer.client.publishVersion(ctx, target); err != nil {
		return 0, err
	}
	slog.InfoContext(ctx, "[MONGODB] index version published", "version", target, "previous", previous, "books", processed)
	if err := indexer.dropVersionsExcept(ctx, previous, target); err != nil {
		slog.WarnContext(ctx, "[MONGODB] drop old index versions", "error", err)
	}
	return processed, nil
}

func (indexer BookIndexer) prepareVersion(ctx context.Context) (previous int, target int, err error) {
	pointer, err := indexer.client.ensureVersionPointer(ctx)
	if err != nil {
		return 0, 0, err
	}
	stored, err := indexer.client.storedVersions(ctx)
	if err != nil {
		return 0, 0, err
	}
	target = max(pointer.Current, pointer.Building, slices.Max(append(stored, 0))) + 1
	if err := indexer.dropVersionsExcept(ctx, pointer.Current); err != nil {
		return 0, 0, err
	}
	if err := ensureVersionIndexes(ctx, indexer.client.collectionsAt(target)); err != nil {
		return 0, 0, err
	}
	if err := indexer.client.startBuilding(ctx, target); err != nil {
		return 0, 0, err
	}
	return pointer.Current, target, nil
}

func fillVersion(ctx context.Context, collections versionCollections, next indexing.NextBook) (int, error) {
	processed := 0
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		book, found, err := next(ctx)
		if err != nil {
			return 0, fmt.Errorf("read next book for rebuild: %w", err)
		}
		if !found {
			return processed, nil
		}
		if err := indexBookInto(ctx, collections, book); err != nil {
			return 0, fmt.Errorf("rebuild book %d: %w", book.Metadata.BookID, err)
		}
		processed++
	}
}

func (indexer BookIndexer) discardVersion(version int) {
	ctx, cancel := context.WithTimeout(context.Background(), discardTimeout)
	defer cancel()
	if err := indexer.client.abandonBuilding(ctx); err != nil {
		slog.WarnContext(ctx, "[MONGODB] clear abandoned index version", "version", version, "error", err)
	}
	if err := indexer.client.dropVersion(ctx, version); err != nil {
		slog.WarnContext(ctx, "[MONGODB] drop abandoned index version", "version", version, "error", err)
	}
}

func (indexer BookIndexer) dropVersionsExcept(ctx context.Context, kept ...int) error {
	stored, err := indexer.client.storedVersions(ctx)
	if err != nil {
		return err
	}
	for _, version := range stored {
		if slices.Contains(kept, version) {
			continue
		}
		if err := indexer.client.dropVersion(ctx, version); err != nil {
			return err
		}
	}
	return nil
}
