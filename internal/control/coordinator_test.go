package control

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

var (
	done     = tasks.Step{State: tasks.StateDone, Elapsed: time.Second}
	failed   = tasks.Step{State: tasks.StateFailed}
	indexed  = tasks.Pipeline{Ingest: done, Index: done}
	rejected = tasks.Pipeline{Ingest: failed}
)

type fakeBoard struct {
	mutex     sync.Mutex
	pipelines map[models.BookID]tasks.Pipeline
	submitted []models.BookID
	readErr   error
	onRead    func(board *fakeBoard)
}

func newFakeBoard(pipelines map[models.BookID]tasks.Pipeline) *fakeBoard {
	return &fakeBoard{pipelines: pipelines, submitted: []models.BookID{}}
}

func (board *fakeBoard) Submit(_ context.Context, kind tasks.Kind, bookIDs []models.BookID) (int, error) {
	board.mutex.Lock()
	defer board.mutex.Unlock()
	if kind != tasks.KindIngest {
		return 0, errors.New("the control module may only submit ingest tasks")
	}
	created := 0
	for _, bookID := range bookIDs {
		if _, listed := board.pipelines[bookID]; !listed {
			board.pipelines[bookID] = tasks.Pipeline{Ingest: tasks.Step{State: tasks.StatePending}}
			created++
		}
		board.submitted = append(board.submitted, bookID)
	}
	return created, nil
}

func (board *fakeBoard) Pipelines(_ context.Context, bookIDs []models.BookID) (map[models.BookID]tasks.Pipeline, error) {
	board.mutex.Lock()
	defer board.mutex.Unlock()
	if board.onRead != nil {
		board.onRead(board)
	}
	if board.readErr != nil {
		return nil, board.readErr
	}
	pipelines := map[models.BookID]tasks.Pipeline{}
	for _, bookID := range bookIDs {
		pipelines[bookID] = board.pipelines[bookID]
	}
	return pipelines, nil
}

func finishEverything(board *fakeBoard) {
	for bookID, pipeline := range board.pipelines {
		if pipeline.Ingest.State == tasks.StatePending {
			board.pipelines[bookID] = indexed
		}
	}
}

func newTestCoordinator(t *testing.T, board *fakeBoard) Coordinator {
	t.Helper()
	coordinator, err := NewCoordinator(board, time.Millisecond)
	if err != nil {
		t.Fatalf("NewCoordinator: %v", err)
	}
	return coordinator
}

func TestRunSubmitsTheBooksNotYetIndexedAndWaitsForThem(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{84: indexed, 404: rejected})
	board.onRead = finishEverything

	summary, err := newTestCoordinator(t, board).Run(context.Background(), []models.BookID{1342, 84, 404, 1342})

	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := Summary{Indexed: 1, Skipped: 1, Failed: 1, IngestElapsed: time.Second, IndexElapsed: time.Second}
	if summary != want {
		t.Fatalf("summary = %+v, want %+v", summary, want)
	}
	if !slices.Equal(board.submitted, []models.BookID{404, 1342}) {
		t.Fatalf("submitted %v, want [404 1342]", board.submitted)
	}
}

func TestRunStopsWaitingWhenTheContextEnds(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{11: indexed})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	summary, err := newTestCoordinator(t, board).Run(ctx, []models.BookID{11, 7})

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run error = %v, want context.DeadlineExceeded", err)
	}
	if summary.Pending != 1 || summary.Skipped != 1 || summary.Total() != 2 {
		t.Fatalf("summary = %+v, want one pending and one skipped book", summary)
	}
}

func TestRunKeepsWaitingThroughAFailedRead(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
	reads := 0
	board.onRead = func(board *fakeBoard) {
		reads++
		board.readErr = nil
		if reads == 2 {
			board.readErr = errors.New("datamart unreachable")
		}
		if reads == 3 {
			finishEverything(board)
		}
	}

	summary, err := newTestCoordinator(t, board).Run(context.Background(), []models.BookID{5})

	if err != nil || summary.Indexed != 1 {
		t.Fatalf("Run = %+v, %v; want book 5 indexed after a failed read", summary, err)
	}
}

func TestRunWithNoCandidatesFinishesAtOnce(t *testing.T) {
	summary, err := newTestCoordinator(t, newFakeBoard(map[models.BookID]tasks.Pipeline{})).Run(context.Background(), nil)

	if err != nil || summary.Total() != 0 {
		t.Fatalf("Run = %+v, %v; want an empty summary", summary, err)
	}
}

func TestNewCoordinatorRejectsAnIncompleteConfig(t *testing.T) {
	if _, err := NewCoordinator(nil, time.Second); !errors.Is(err, ErrMissingDependency) {
		t.Errorf("NewCoordinator(nil) = %v, want ErrMissingDependency", err)
	}
	if _, err := NewCoordinator(newFakeBoard(nil), 0); err == nil {
		t.Error("NewCoordinator accepted a zero poll interval")
	}
}
