package mongodb

import (
	"context"
	"testing"
	"time"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/tasks"
)

func indexedSince(t *testing.T, queue TaskQueue, since time.Time) indexpublisher.IndexChanges {
	t.Helper()
	changes, err := queue.IndexedSince(context.Background(), since)
	if err != nil {
		t.Fatalf("IndexedSince: %v", err)
	}
	return changes
}

func failNext(t *testing.T, queue TaskQueue, kind tasks.Kind) tasks.Task {
	t.Helper()
	task, claimed := claim(t, queue, kind, time.Minute)
	if !claimed {
		t.Fatalf("no %s task to claim", kind)
	}
	if err := queue.Fail(context.Background(), task, "test failure"); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	return task
}

func TestIndexedSinceReportsTheFirstAndLastIndexTaskDone(t *testing.T) {
	queue := liveTaskQueue(t)
	if changes := indexedSince(t, queue, time.Time{}); !changes.Last.IsZero() {
		t.Fatalf("an empty task list reports updates %+v", changes)
	}
	submit(t, queue, tasks.KindIndex, 1)
	completeNext(t, queue, tasks.KindIndex)
	first := indexedSince(t, queue, time.Time{})
	time.Sleep(20 * time.Millisecond)
	submit(t, queue, tasks.KindIndex, 2)
	completeNext(t, queue, tasks.KindIndex)

	both := indexedSince(t, queue, time.Time{})
	if !both.First.Equal(first.Last) || !both.Last.After(both.First) {
		t.Fatalf("IndexedSince(zero) = %+v, want first %v and a later last", both, first.Last)
	}
	if later := indexedSince(t, queue, both.First); !later.First.Equal(both.Last) || !later.Last.Equal(both.Last) {
		t.Errorf("IndexedSince(first) = %+v, want only the second task at %v", later, both.Last)
	}
	submit(t, queue, tasks.KindIngest, 3)
	completeNext(t, queue, tasks.KindIngest)
	submit(t, queue, tasks.KindIndex, 4)
	failNext(t, queue, tasks.KindIndex)
	if none := indexedSince(t, queue, both.Last); !none.First.IsZero() || !none.Last.IsZero() {
		t.Errorf("IndexedSince(last) = %+v, want nothing: ingest and failed index tasks change no index", none)
	}
}

func TestResetFailedTaskWaitsUntilTheTaskFailedLongEnough(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindPublish, 4)
	failed := failNext(t, queue, tasks.KindPublish)

	if reset, err := queue.ResetFailedTask(context.Background(), failed.ID, time.Hour); err != nil || reset {
		t.Fatalf("ResetFailedTask right after the failure = %t, %v, want false", reset, err)
	}
	if reset, err := queue.ResetFailedTask(context.Background(), failed.ID, 0); err != nil || !reset {
		t.Fatalf("ResetFailedTask = %t, %v, want true", reset, err)
	}
	again, claimed := claim(t, queue, tasks.KindPublish, time.Minute)
	if !claimed || again.ID != failed.ID || again.Attempts != 1 {
		t.Fatalf("claim after the reset = %+v, %t, want %s at attempt 1", again, claimed, failed.ID)
	}
	if reset, err := queue.ResetFailedTask(context.Background(), failed.ID, 0); err != nil || reset {
		t.Errorf("ResetFailedTask on a claimed task = %t, %v, want false", reset, err)
	}
}
