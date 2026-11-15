package indexing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"boogle-engine/internal/indexer"
	"boogle-engine/internal/models"
)

const statsTimeout = 5 * time.Second

var ErrMissingPort = errors.New("indexing service needs a book source, an index writer, a rebuild locker and index metrics")

var _ BookIndex = (*Service)(nil)

type Service struct {
	ports      Ports
	rebuilding atomic.Bool
	lastUpdate atomic.Int64
}

func NewService(ports Ports) (*Service, error) {
	if ports.Source == nil || ports.Writer == nil || ports.Locker == nil || ports.Metrics == nil {
		return nil, ErrMissingPort
	}
	service := &Service{ports: ports}
	service.markUpdated()
	return service, nil
}

func (service *Service) IndexBook(ctx context.Context, bookID models.BookID) error {
	input, err := service.prepare(ctx, bookID)
	if err != nil {
		return err
	}
	if err := service.ports.Writer.IndexBook(ctx, input); err != nil {
		return fmt.Errorf("write book %d to the index: %w", bookID, err)
	}
	service.markUpdated()
	return nil
}

func (service *Service) Rebuild(ctx context.Context) (RebuildReport, error) {
	lease, err := service.ports.Locker.AcquireRebuildLease(ctx)
	if errors.Is(err, ErrRebuildInProgress) {
		return RebuildReport{}, ErrRebuildInProgress
	}
	if err != nil {
		return RebuildReport{}, fmt.Errorf("claim rebuild lease: %w", err)
	}
	defer releaseLease(lease)
	if !service.rebuilding.CompareAndSwap(false, true) {
		return RebuildReport{}, ErrRebuildInProgress
	}
	startedAt := time.Now()
	processed, err := service.buildFreshIndex(ctx)
	service.rebuilding.Store(false)
	if err != nil {
		return RebuildReport{}, err
	}
	service.markUpdated()
	return RebuildReport{BooksProcessed: processed, Elapsed: time.Since(startedAt)}, nil
}

func (service *Service) Stats() IndexStats {
	ctx, cancel := context.WithTimeout(context.Background(), statsTimeout)
	defer cancel()
	return IndexStats{
		BooksIndexed: service.publishedBooks(ctx),
		LastUpdate:   time.Unix(0, service.lastUpdate.Load()).UTC(),
		SizeBytes:    service.dataSize(ctx),
	}
}

func (service *Service) prepare(ctx context.Context, bookID models.BookID) (models.IndexBookInput, error) {
	book, err := service.ports.Source.ReadBook(ctx, bookID)
	if err != nil {
		return models.IndexBookInput{}, fmt.Errorf("read book %d: %w", bookID, err)
	}
	return models.IndexBookInput{
		Metadata: indexer.ExtractMetadata(book.ID, book.Header),
		Tokens:   indexer.ProcessText(book.Body),
	}, nil
}

func (service *Service) buildFreshIndex(ctx context.Context) (int, error) {
	stream := &bookStream{service: service}
	processed, err := service.ports.Writer.Rebuild(ctx, stream.next)
	if err != nil {
		return 0, fmt.Errorf("rebuild index: %w", err)
	}
	return processed, nil
}

type bookStream struct {
	service  *Service
	bookIDs  []models.BookID
	listed   bool
	position int
}

func (stream *bookStream) next(ctx context.Context) (models.IndexBookInput, bool, error) {
	if err := ctx.Err(); err != nil {
		return models.IndexBookInput{}, false, err
	}
	if err := stream.list(ctx); err != nil {
		return models.IndexBookInput{}, false, err
	}
	if stream.position >= len(stream.bookIDs) {
		return models.IndexBookInput{}, false, nil
	}
	bookID := stream.bookIDs[stream.position]
	stream.position++
	input, err := stream.service.prepare(ctx, bookID)
	if err != nil {
		return models.IndexBookInput{}, false, err
	}
	return input, true, nil
}

func (stream *bookStream) list(ctx context.Context) error {
	if stream.listed {
		return nil
	}
	bookIDs, err := stream.service.ports.Source.ListBookIDs(ctx)
	if err != nil {
		return fmt.Errorf("list source books: %w", err)
	}
	stream.bookIDs, stream.listed = bookIDs, true
	return nil
}

func (service *Service) publishedBooks(ctx context.Context) int {
	count, err := service.ports.Metrics.CountPublishedBooks(ctx)
	if err != nil {
		slog.WarnContext(ctx, "[INDEXING] count published books", "error", err)
		return 0
	}
	return count
}

func (service *Service) dataSize(ctx context.Context) uint64 {
	size, err := service.ports.Metrics.DataSizeBytes(ctx)
	if err != nil {
		slog.WarnContext(ctx, "[INDEXING] measure index size", "error", err)
		return 0
	}
	return size
}

func (service *Service) markUpdated() {
	service.lastUpdate.Store(time.Now().UnixNano())
}

func releaseLease(lease RebuildLease) {
	if err := lease.Release(); err != nil {
		slog.Error("[INDEXING] release rebuild lease", "error", err)
	}
}
