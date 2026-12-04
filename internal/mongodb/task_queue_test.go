package mongodb

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"testing"
	"time"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

func liveTaskQueue(t *testing.T) TaskQueue {
	t.Helper()
	client := liveClient(t)
	resetDatamart(t, client)
	if err := client.EnsureIndexes(context.Background()); err != nil {
		t.Fatalf("EnsureIndexes: %v", err)
	}
	return NewTaskQueue(client)
}

func submit(t *testing.T, queue TaskQueue, kind tasks.Kind, bookIDs ...models.BookID) int {
	t.Helper()
	created, err := queue.Submit(context.Background(), kind, bookIDs)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	return created
}

func claim(t *testing.T, queue TaskQueue, kind tasks.Kind, lease time.Duration) (tasks.Task, bool) {
	t.Helper()
	task, claimed, err := queue.Claim(context.Background(), kind, "node-test", lease)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	return task, claimed
}

func TestSubmitCreatesEachTaskOnce(t *testing.T) {
	queue := liveTaskQueue(t)

	if created := submit(t, queue, tasks.KindIngest, 1, 2); created != 2 {
		t.Fatalf("first submit created %d tasks, want 2", created)
	}
	task, _ := claim(t, queue, tasks.KindIngest, time.Minute)
	if err := queue.Complete(context.Background(), task); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if created := submit(t, queue, tasks.KindIngest, 1, 2, 3); created != 1 {
		t.Fatalf("second submit created %d tasks, want only book 3", created)
	}
	pipelines, err := queue.Pipelines(context.Background(), []models.BookID{task.BookID})
	if err != nil || pipelines[task.BookID].Ingest.State != tasks.StateDone {
		t.Fatalf("resubmitting a done task changed it: %+v, %v", pipelines, err)
	}
}

func TestClaimTakesTheOldestTaskOfItsKindOnce(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindIngest, 20)
	submit(t, queue, tasks.KindIndex, 10)

	task, claimed := claim(t, queue, tasks.KindIngest, time.Minute)
	want := tasks.Task{ID: "ingest:20", Kind: tasks.KindIngest, BookID: 20, Owner: "node-test", Token: 1, Attempts: 1}
	if !claimed || task != want {
		t.Fatalf("Claim = %+v, %t, want %+v", task, claimed, want)
	}
	if _, claimedAgain := claim(t, queue, tasks.KindIngest, time.Minute); claimedAgain {
		t.Fatal("a task under a live lease was claimed twice")
	}
}

func TestExpiredLeaseLetsAnotherWorkerTakeOverAndFencesTheOldOne(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindIndex, 7)
	first, _ := claim(t, queue, tasks.KindIndex, 50*time.Millisecond)
	time.Sleep(200 * time.Millisecond)

	second, claimed := claim(t, queue, tasks.KindIndex, time.Minute)
	if !claimed || second.Token != first.Token+1 || second.Attempts != 2 {
		t.Fatalf("takeover = %+v, %t, want token %d and attempt 2", second, claimed, first.Token+1)
	}
	if err := queue.Complete(context.Background(), first); !errors.Is(err, tasks.ErrLeaseLost) {
		t.Fatalf("stale Complete = %v, want ErrLeaseLost", err)
	}
	if err := queue.Renew(context.Background(), first, time.Minute); !errors.Is(err, tasks.ErrLeaseLost) {
		t.Fatalf("stale Renew = %v, want ErrLeaseLost", err)
	}
	if err := queue.Complete(context.Background(), second); err != nil {
		t.Fatalf("Complete by the new owner: %v", err)
	}
}

func TestRetriedTaskWaitsForItsDelay(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindIngest, 3)
	task, _ := claim(t, queue, tasks.KindIngest, time.Minute)

	if err := queue.Retry(context.Background(), task, "mirror timed out", time.Hour); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	if _, claimed := claim(t, queue, tasks.KindIngest, time.Minute); claimed {
		t.Fatal("a task was claimed before its retry delay")
	}
}

func TestResetFailedMakesFailedTasksClaimableAgain(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindIngest, 9)
	task, _ := claim(t, queue, tasks.KindIngest, time.Minute)
	if err := queue.Fail(context.Background(), task, "book not found"); err != nil {
		t.Fatalf("Fail: %v", err)
	}

	reset, err := queue.ResetFailed(context.Background())
	if err != nil || !slices.Equal(reset, []models.BookID{9}) {
		t.Fatalf("ResetFailed = %v, %v, want [9]", reset, err)
	}
	again, claimed := claim(t, queue, tasks.KindIngest, time.Minute)
	if !claimed || again.Attempts != 1 || again.Token != task.Token+1 {
		t.Fatalf("claim after reset = %+v, %t, want attempt 1 and a new token", again, claimed)
	}
}

func TestPipelinesAndIndexedIDsReflectTheSteps(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindIngest, 1, 2)
	submit(t, queue, tasks.KindIndex, 1)
	completeNext(t, queue, tasks.KindIngest)
	completeNext(t, queue, tasks.KindIndex)

	pipelines, err := queue.Pipelines(context.Background(), []models.BookID{1, 2, 3})
	if err != nil {
		t.Fatalf("Pipelines: %v", err)
	}
	outcomes := []tasks.Outcome{pipelines[1].Outcome(), pipelines[2].Outcome(), pipelines[3].Outcome()}
	if !slices.Equal(outcomes, []tasks.Outcome{tasks.OutcomeIndexed, tasks.OutcomeInProgress, tasks.OutcomeInProgress}) {
		t.Fatalf("outcomes = %v", outcomes)
	}
	indexed, err := queue.IndexedIDs(context.Background())
	if err != nil || !slices.Equal(indexed, []models.BookID{1}) {
		t.Fatalf("IndexedIDs = %v, %v, want [1]", indexed, err)
	}
}

func completeNext(t *testing.T, queue TaskQueue, kind tasks.Kind) {
	t.Helper()
	task, claimed := claim(t, queue, kind, time.Minute)
	if !claimed {
		t.Fatalf("no %s task to claim", kind)
	}
	if err := queue.Complete(context.Background(), task); err != nil {
		t.Fatalf("Complete: %v", err)
	}
}

func TestBookTasksListsEveryIngestAndIndexTask(t *testing.T) {
	queue := liveTaskQueue(t)
	submit(t, queue, tasks.KindIngest, 1)
	submit(t, queue, tasks.KindIndex, 1)
	submit(t, queue, tasks.KindPublish, 7)
	completeNext(t, queue, tasks.KindIngest)
	submit(t, queue, tasks.KindIngest, 2)

	records, err := queue.BookTasks(context.Background())

	if err != nil {
		t.Fatalf("BookTasks: %v", err)
	}
	got := []string{}
	for _, record := range records {
		got = append(got, fmt.Sprintf("%s:%d:%s:%d", record.Kind, record.BookID, record.State, record.Attempts))
	}
	sort.Strings(got)
	want := []string{"index:1:pending:0", "ingest:1:done:1", "ingest:2:pending:0"}
	if !slices.Equal(got, want) {
		t.Fatalf("records = %v, want %v", got, want)
	}
	for _, record := range records {
		if record.State == tasks.StateDone && (record.Owner != "node-test" || record.CompletedAt.IsZero()) {
			t.Fatalf("done record = %+v, want its owner and completion time", record)
		}
	}
}
