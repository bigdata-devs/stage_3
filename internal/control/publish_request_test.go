package control

import (
	"context"
	"errors"
	"testing"
	"time"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

type fakePublishBoard struct {
	submitted []tasks.ID
	states    []tasks.State
	reason    string
	reads     int
	pointer   *fakeSnapshotReader
}

func (board *fakePublishBoard) Submit(_ context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error) {
	for _, bookID := range bookIDs {
		board.submitted = append(board.submitted, tasks.IDFor(kind, bookID))
	}
	return len(bookIDs), nil
}

func (board *fakePublishBoard) TaskState(context.Context, tasks.ID) (tasks.State, string, bool, error) {
	state := board.states[min(board.reads, len(board.states)-1)]
	board.reads++
	if state == tasks.StateDone {
		board.pointer.current = indexpublisher.Published{Sequence: board.pointer.current.Sequence + 1}
	}
	return state, board.reason, true, nil
}

type fakeSnapshotReader struct {
	current indexpublisher.Published
}

func (reader *fakeSnapshotReader) PublishedSnapshot(context.Context) (indexpublisher.Published, error) {
	return reader.current, nil
}

func newPublishRequest(t *testing.T, states ...tasks.State) (PublishRequest, *fakePublishBoard) {
	t.Helper()
	pointer := &fakeSnapshotReader{current: indexpublisher.Published{Sequence: 6}}
	board := &fakePublishBoard{states: states, pointer: pointer, reason: "datamart down"}
	request, err := NewPublishRequest(board, pointer, time.Millisecond)
	if err != nil {
		t.Fatalf("NewPublishRequest: %v", err)
	}
	return request, board
}

func TestPublishRequestSubmitsTheNextSequenceAndWaitsForIt(t *testing.T) {
	request, board := newPublishRequest(t, tasks.StatePending, tasks.StateClaimed, tasks.StateDone)

	published, err := request.Run(context.Background())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(board.submitted) != 1 || board.submitted[0] != "publish:7" {
		t.Fatalf("submitted %v, want [publish:7]", board.submitted)
	}
	if published.Sequence != 7 || board.reads != 3 {
		t.Fatalf("returned sequence %d after %d reads; want 7 after 3", published.Sequence, board.reads)
	}
}

func TestPublishRequestReportsAFailedTask(t *testing.T) {
	request, _ := newPublishRequest(t, tasks.StateClaimed, tasks.StateFailed)
	if _, err := request.Run(context.Background()); !errors.Is(err, ErrPublishFailed) {
		t.Fatalf("expected ErrPublishFailed, got %v", err)
	}
}

func TestPublishRequestStopsWaitingWhenTheContextEnds(t *testing.T) {
	request, _ := newPublishRequest(t, tasks.StatePending)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := request.Run(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the context deadline, got %v", err)
	}
}

func TestNewPublishRequestNeedsItsDependencies(t *testing.T) {
	if _, err := NewPublishRequest(nil, &fakeSnapshotReader{}, time.Second); !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("expected ErrMissingDependency, got %v", err)
	}
}
