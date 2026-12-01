package mongodb

import (
	"context"
	"testing"
	"time"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

func emptyPointer(t *testing.T) (SnapshotPointer, Client) {
	t.Helper()
	client := liveClient(t)
	resetDatamart(t, client)
	return NewSnapshotPointer(client), client
}

func publishedAt(sequence int) indexpublisher.Published {
	return indexpublisher.Published{
		Sequence: sequence, Key: indexpublisher.SnapshotKey(sequence), SHA256: "abc", Bytes: 1024,
		IndexVersion: 1, Books: 20, Postings: 133200,
		ExportedFrom: time.Date(2026, 11, 29, 20, 0, sequence, 0, time.UTC), PreviousKey: indexpublisher.SnapshotKey(sequence - 1),
	}
}

func TestSnapshotPointerStartsEmpty(t *testing.T) {
	pointer, _ := emptyPointer(t)
	published, err := pointer.PublishedSnapshot(context.Background())
	if err != nil || published != (indexpublisher.Published{}) {
		t.Fatalf("PublishedSnapshot = %+v, %v; want a zero snapshot", published, err)
	}
}

func TestSnapshotPointerAdvancesOnlyFromTheSequenceItNames(t *testing.T) {
	pointer, _ := emptyPointer(t)
	steps := []struct {
		from  int
		next  int
		moved bool
	}{
		{from: 0, next: 1, moved: true},
		{from: 0, next: 2, moved: false},
		{from: 5, next: 6, moved: false},
		{from: 1, next: 2, moved: true},
	}
	for _, step := range steps {
		moved, err := pointer.AdvanceSnapshot(context.Background(), step.from, publishedAt(step.next))
		if err != nil || moved != step.moved {
			t.Fatalf("AdvanceSnapshot(%d -> %d) = %v, %v; want %v", step.from, step.next, moved, err, step.moved)
		}
	}
	published, err := pointer.PublishedSnapshot(context.Background())
	if drift := time.Since(published.PublishedAt); err != nil || drift > time.Minute || drift < -time.Minute {
		t.Fatalf("PublishedSnapshot = %+v, %v; want published_at set by the datamart just now", published, err)
	}
	published.PublishedAt = time.Time{}
	if published != publishedAt(2) {
		t.Fatalf("PublishedSnapshot = %+v; want %+v", published, publishedAt(2))
	}
}

func TestServerTimeIsTheDatamartClock(t *testing.T) {
	pointer, _ := emptyPointer(t)
	now, err := pointer.ServerTime(context.Background())
	if err != nil {
		t.Fatalf("ServerTime: %v", err)
	}
	if drift := time.Since(now); drift > time.Minute || drift < -time.Minute {
		t.Fatalf("datamart time %v is %v away from this machine's", now, drift)
	}
}

func TestPublishTasksStayOutOfTheBookPipelines(t *testing.T) {
	_, client := emptyPointer(t)
	queue := NewTaskQueue(client)
	if _, err := queue.Submit(context.Background(), tasks.KindIngest, []models.BookID{13}); err != nil {
		t.Fatalf("Submit ingest: %v", err)
	}
	if _, err := queue.Submit(context.Background(), tasks.KindPublish, []models.BookID{13}); err != nil {
		t.Fatalf("Submit publish: %v", err)
	}
	pipelines, err := queue.Pipelines(context.Background(), []models.BookID{13})
	if err != nil {
		t.Fatalf("Pipelines: %v", err)
	}
	if pipeline := pipelines[13]; pipeline.Ingest.State != tasks.StatePending || pipeline.Index.State != "" {
		t.Fatalf("pipeline of book 13 = %+v; publish:13 must not count as its index step", pipeline)
	}
}

func TestTaskStateReportsAPublishTask(t *testing.T) {
	_, client := emptyPointer(t)
	queue := NewTaskQueue(client)
	if _, err := queue.Submit(context.Background(), tasks.KindPublish, []models.BookID{14}); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	state, _, found, err := queue.TaskState(context.Background(), tasks.IDFor(tasks.KindPublish, 14))
	if err != nil || !found || state != tasks.StatePending {
		t.Fatalf("TaskState(publish:14) = %q, %v, %v; want pending", state, found, err)
	}
	if _, _, found, err := queue.TaskState(context.Background(), "publish:99"); err != nil || found {
		t.Fatalf("TaskState(publish:99) = %v, %v; want not found", found, err)
	}
}
