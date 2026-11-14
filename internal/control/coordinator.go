package control

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// Summary counts the books of one run. Skipped books were already indexed before it started;
// Pending books were still in progress when the run stopped waiting. IngestElapsed and
// IndexElapsed add up the finished steps of the books this run waited for.
type Summary struct {
	Indexed       int
	Skipped       int
	Failed        int
	Pending       int
	IngestElapsed time.Duration
	IndexElapsed  time.Duration
}

func (summary Summary) Total() int {
	return summary.Indexed + summary.Skipped + summary.Failed + summary.Pending
}

// Coordinator submits the ingest task of every candidate book to the shared task list and waits
// until each one is indexed or failed. The workers do the work; the coordinator only watches.
type Coordinator struct {
	board        TaskBoard
	pollInterval time.Duration
}

func NewCoordinator(board TaskBoard, pollInterval time.Duration) (Coordinator, error) {
	if board == nil {
		return Coordinator{}, ErrMissingDependency
	}
	if pollInterval <= 0 {
		return Coordinator{}, fmt.Errorf("poll interval must be positive, got %s", pollInterval)
	}
	return Coordinator{board: board, pollInterval: pollInterval}, nil
}

// Run returns the summary of the candidates when they are all settled, or what it saw last
// together with ctx's error when ctx ends first.
func (coordinator Coordinator) Run(ctx context.Context, candidates []models.BookID) (Summary, error) {
	candidates = distinct(candidates)
	before, err := coordinator.board.Pipelines(ctx, candidates)
	if err != nil {
		return Summary{}, fmt.Errorf("read the task list: %w", err)
	}
	waiting := booksNotIndexed(candidates, before)
	created, err := coordinator.board.Submit(ctx, tasks.KindIngest, waiting)
	if err != nil {
		return Summary{}, err
	}
	slog.Info("[CONTROL] ingest tasks submitted",
		"new", created, "already_listed", len(waiting)-created, "already_indexed", len(candidates)-len(waiting))
	final, err := coordinator.waitFor(ctx, waiting)
	summary := summarize(final)
	summary.Skipped = len(candidates) - len(waiting)
	return summary, err
}

func (coordinator Coordinator) waitFor(ctx context.Context, bookIDs []models.BookID) (map[models.BookID]tasks.Pipeline, error) {
	latest := emptyPipelines(bookIDs)
	reported := Summary{}
	for {
		pipelines, err := coordinator.board.Pipelines(ctx, bookIDs)
		if err == nil {
			latest = pipelines
			reported = reportProgress(summarize(latest), reported)
		} else if ctx.Err() == nil {
			slog.Warn("[CONTROL] could not read the task list, will try again", "error", err)
		}
		if allSettled(latest) {
			return latest, nil
		}
		if err := pause(ctx, coordinator.pollInterval); err != nil {
			return latest, err
		}
	}
}

func reportProgress(current Summary, reported Summary) Summary {
	if current.Indexed != reported.Indexed || current.Failed != reported.Failed {
		slog.Info("[CONTROL] progress", "indexed", current.Indexed, "failed", current.Failed, "in_progress", current.Pending)
	}
	return current
}

func summarize(pipelines map[models.BookID]tasks.Pipeline) Summary {
	summary := Summary{}
	for _, pipeline := range pipelines {
		switch pipeline.Outcome() {
		case tasks.OutcomeIndexed:
			summary.Indexed++
		case tasks.OutcomeFailed:
			summary.Failed++
		default:
			summary.Pending++
		}
		summary.IngestElapsed += pipeline.Ingest.Elapsed
		summary.IndexElapsed += pipeline.Index.Elapsed
	}
	return summary
}

func allSettled(pipelines map[models.BookID]tasks.Pipeline) bool {
	for _, pipeline := range pipelines {
		if pipeline.Outcome() == tasks.OutcomeInProgress {
			return false
		}
	}
	return true
}

func booksNotIndexed(candidates []models.BookID, pipelines map[models.BookID]tasks.Pipeline) []models.BookID {
	waiting := []models.BookID{}
	for _, bookID := range candidates {
		if pipelines[bookID].Outcome() != tasks.OutcomeIndexed {
			waiting = append(waiting, bookID)
		}
	}
	return waiting
}

func emptyPipelines(bookIDs []models.BookID) map[models.BookID]tasks.Pipeline {
	pipelines := make(map[models.BookID]tasks.Pipeline, len(bookIDs))
	for _, bookID := range bookIDs {
		pipelines[bookID] = tasks.Pipeline{}
	}
	return pipelines
}

func distinct(bookIDs []models.BookID) []models.BookID {
	unique := append([]models.BookID{}, bookIDs...)
	slices.Sort(unique)
	return slices.Compact(unique)
}

func pause(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
