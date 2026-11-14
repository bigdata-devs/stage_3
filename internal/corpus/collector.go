package corpus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"boogle-engine/internal/crawler"
	"boogle-engine/internal/models"
)

// Pacing keeps the downloads polite: one download every Delay, and up to Attempts tries per book
// on transient failures, waiting InitialBackoff before the first retry and doubling it each time.
type Pacing struct {
	Delay          time.Duration
	Attempts       int
	InitialBackoff time.Duration
}

// Collector fills the mirror with corpus books, taking each book from the mirror when it is
// already there and from the source otherwise. It is not safe for concurrent use.
type Collector struct {
	source    TextSource
	mirror    Mirror
	pacing    Pacing
	logger    *slog.Logger
	sleep     func(ctx context.Context, duration time.Duration) error
	downloads int
}

// NewCollector builds a Collector. Pacing.Attempts must be at least 1.
func NewCollector(source TextSource, mirror Mirror, pacing Pacing, logger *slog.Logger) (*Collector, error) {
	if pacing.Attempts < 1 {
		return nil, fmt.Errorf("pacing attempts must be at least 1, got %d", pacing.Attempts)
	}
	return &Collector{source: source, mirror: mirror, pacing: pacing, logger: logger, sleep: sleepContext}, nil
}

func (collector *Collector) acquire(ctx context.Context, bookID models.BookID) ([]byte, bool, error) {
	content, found, err := collector.mirror.Read(bookID)
	if err != nil || found {
		return content, found && isSplittable(bookID, content), err
	}
	content, err = collector.download(ctx, bookID)
	if errors.Is(err, models.ErrBookUnavailable) {
		collector.logger.Info("[CORPUS] book skipped", "book_id", bookID, "reason", err)
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !isSplittable(bookID, content) {
		collector.logger.Info("[CORPUS] book skipped", "book_id", bookID, "reason", "no START/END markers")
		return nil, false, nil
	}
	return content, true, collector.mirror.Write(bookID, content)
}

func (collector *Collector) download(ctx context.Context, bookID models.BookID) ([]byte, error) {
	backoff := collector.pacing.InitialBackoff
	for attempt := 1; ; attempt++ {
		if err := collector.waitTurn(ctx); err != nil {
			return nil, err
		}
		text, err := collector.source.FetchText(ctx, bookID)
		if err == nil {
			return []byte(text), nil
		}
		if !errors.Is(err, models.ErrTransient) || attempt >= collector.pacing.Attempts {
			return nil, err
		}
		collector.logger.Warn("[CORPUS] download failed, retrying", "book_id", bookID, "attempt", attempt, "error", err)
		if err := collector.sleep(ctx, backoff); err != nil {
			return nil, err
		}
		backoff *= 2
	}
}

func (collector *Collector) waitTurn(ctx context.Context) error {
	collector.downloads++
	if collector.downloads == 1 {
		return nil
	}
	return collector.sleep(ctx, collector.pacing.Delay)
}

func isSplittable(bookID models.BookID, content []byte) bool {
	_, err := crawler.SplitBookText(bookID, string(content))
	return err == nil
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
