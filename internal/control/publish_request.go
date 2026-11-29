package control

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// ErrPublishFailed means the publish task a request submitted ended failed.
var ErrPublishFailed = errors.New("the publish task failed")

// PublishBoard is the shared task list as a publish request needs it: add the publish task and
// read how it is going.
type PublishBoard interface {
	Submit(ctx context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error)
	TaskState(ctx context.Context, id tasks.ID) (tasks.State, string, bool, error)
}

// SnapshotReader reads the Design A snapshot pointer.
type SnapshotReader interface {
	PublishedSnapshot(ctx context.Context) (indexpublisher.Published, error)
}

// PublishRequest asks the cluster for a new index snapshot by hand (Design A, DECISIONS.md #25):
// it submits the next publish task and waits until a worker with the indexing role finishes it.
type PublishRequest struct {
	board        PublishBoard
	pointer      SnapshotReader
	pollInterval time.Duration
}

// NewPublishRequest builds a publish request that checks the task every pollInterval.
func NewPublishRequest(board PublishBoard, pointer SnapshotReader, pollInterval time.Duration) (PublishRequest, error) {
	if board == nil || pointer == nil {
		return PublishRequest{}, ErrMissingDependency
	}
	if pollInterval <= 0 {
		return PublishRequest{}, fmt.Errorf("poll interval must be positive, got %s", pollInterval)
	}
	return PublishRequest{board: board, pointer: pointer, pollInterval: pollInterval}, nil
}

// Run submits publish:<n>, n one past the published sequence, waits until the task is done or
// failed, and returns the snapshot the pointer names afterwards.
func (request PublishRequest) Run(ctx context.Context) (indexpublisher.Published, error) {
	current, err := request.pointer.PublishedSnapshot(ctx)
	if err != nil {
		return indexpublisher.Published{}, err
	}
	sequence := models.BookID(current.Sequence + 1)
	if _, err := request.board.Submit(ctx, tasks.KindPublish, []models.BookID{sequence}); err != nil {
		return indexpublisher.Published{}, err
	}
	id := tasks.IDFor(tasks.KindPublish, sequence)
	slog.InfoContext(ctx, "[CONTROL] publish task submitted", "task_id", id, "published_sequence", current.Sequence)
	if err := request.wait(ctx, id); err != nil {
		return indexpublisher.Published{}, err
	}
	return request.pointer.PublishedSnapshot(ctx)
}

func (request PublishRequest) wait(ctx context.Context, id tasks.ID) error {
	ticker := time.NewTicker(request.pollInterval)
	defer ticker.Stop()
	for {
		state, reason, _, err := request.board.TaskState(ctx, id)
		if err != nil {
			return err
		}
		switch state {
		case tasks.StateDone:
			return nil
		case tasks.StateFailed:
			return fmt.Errorf("%w: %s: %s", ErrPublishFailed, id, reason)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for %s (last seen %s): %w", id, state, ctx.Err())
		case <-ticker.C:
		}
	}
}
