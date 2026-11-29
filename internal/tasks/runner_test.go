package tasks

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"boogle-engine/internal/logctx"
	"boogle-engine/internal/models"
)

type recordedCall struct {
	operation string
	task      ID
	delay     time.Duration
}

type fakeQueue struct {
	mutex     sync.Mutex
	waiting   []Task
	calls     []recordedCall
	submitted []ID
	renewErr  error
	settled   chan struct{}
}

func newFakeQueue(waiting ...Task) *fakeQueue {
	return &fakeQueue{waiting: waiting, calls: []recordedCall{}, submitted: []ID{}, settled: make(chan struct{}, 10)}
}

func (queue *fakeQueue) Submit(_ context.Context, kind Kind, bookIDs []models.BookID) (int, error) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	for _, bookID := range bookIDs {
		queue.submitted = append(queue.submitted, IDFor(kind, bookID))
	}
	return len(bookIDs), nil
}

func (queue *fakeQueue) Claim(context.Context, Kind, string, time.Duration) (Task, bool, error) {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	if len(queue.waiting) == 0 {
		return Task{}, false, nil
	}
	task := queue.waiting[0]
	queue.waiting = queue.waiting[1:]
	return task, true, nil
}

func (queue *fakeQueue) Renew(context.Context, Task, time.Duration) error {
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	return queue.renewErr
}

func (queue *fakeQueue) Complete(_ context.Context, task Task) error {
	return queue.record(recordedCall{operation: "complete", task: task.ID})
}

func (queue *fakeQueue) Retry(_ context.Context, task Task, _ string, delay time.Duration) error {
	return queue.record(recordedCall{operation: "retry", task: task.ID, delay: delay})
}

func (queue *fakeQueue) Fail(_ context.Context, task Task, _ string) error {
	return queue.record(recordedCall{operation: "fail", task: task.ID})
}

func (queue *fakeQueue) record(call recordedCall) error {
	queue.mutex.Lock()
	queue.calls = append(queue.calls, call)
	queue.mutex.Unlock()
	queue.settled <- struct{}{}
	return nil
}

func (queue *fakeQueue) waitSettled(t *testing.T) recordedCall {
	t.Helper()
	select {
	case <-queue.settled:
	case <-time.After(5 * time.Second):
		t.Fatal("no task was settled")
	}
	queue.mutex.Lock()
	defer queue.mutex.Unlock()
	return queue.calls[len(queue.calls)-1]
}

func claimedTask(kind Kind, bookID models.BookID, attempts int) Task {
	return Task{ID: IDFor(kind, bookID), Kind: kind, BookID: bookID, Owner: "node-a", Token: int64(attempts), Attempts: attempts}
}

func startRunner(t *testing.T, queue *fakeQueue, kind Kind, handle Handler) context.CancelFunc {
	t.Helper()
	runner, err := NewRunner(RunnerConfig{
		Queue: queue, Kind: kind, Owner: "node-a", Handle: handle, Slots: 1,
		Lease: 30 * time.Millisecond, PollInterval: time.Millisecond, MaxAttempts: 3, Backoff: time.Second,
	})
	if err != nil {
		t.Fatalf("NewRunner: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { runner.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	return cancel
}

func TestDoneIngestTaskChainsTheIndexTask(t *testing.T) {
	queue := newFakeQueue(claimedTask(KindIngest, 1342, 1))
	startRunner(t, queue, KindIngest, func(context.Context, models.BookID) error { return nil })

	if call := queue.waitSettled(t); call.operation != "complete" || call.task != "ingest:1342" {
		t.Fatalf("settled with %+v, want complete of ingest:1342", call)
	}
	if !slices.Equal(queue.submitted, []ID{"index:1342"}) {
		t.Fatalf("submitted %v, want [index:1342]", queue.submitted)
	}
}

func TestDoneIndexTaskChainsNothing(t *testing.T) {
	queue := newFakeQueue(claimedTask(KindIndex, 84, 1))
	startRunner(t, queue, KindIndex, func(context.Context, models.BookID) error { return nil })

	if call := queue.waitSettled(t); call.operation != "complete" || len(queue.submitted) != 0 {
		t.Fatalf("settled with %+v and submitted %v, want complete and nothing submitted", call, queue.submitted)
	}
}

func TestPublishTaskRunsWithItsSequenceAndChainsNothing(t *testing.T) {
	queue := newFakeQueue(claimedTask(KindPublish, 14, 1))
	received := make(chan models.BookID, 1)
	startRunner(t, queue, KindPublish, func(_ context.Context, sequence models.BookID) error {
		received <- sequence
		return nil
	})

	if call := queue.waitSettled(t); call.operation != "complete" || call.task != "publish:14" {
		t.Fatalf("settled with %+v, want complete of publish:14", call)
	}
	if sequence := <-received; sequence != 14 || len(queue.submitted) != 0 {
		t.Fatalf("handler got %d and the runner submitted %v; want 14 and nothing", sequence, queue.submitted)
	}
}

func TestFailuresAreRetriedWithGrowingBackoffOrFailed(t *testing.T) {
	transient := fmt.Errorf("%w: mirror timed out", models.ErrTransient)
	cases := []struct {
		name      string
		attempts  int
		err       error
		operation string
		delay     time.Duration
	}{
		{name: "first transient failure", attempts: 1, err: transient, operation: "retry", delay: time.Second},
		{name: "second transient failure", attempts: 2, err: transient, operation: "retry", delay: 2 * time.Second},
		{name: "attempts exhausted", attempts: 3, err: transient, operation: "fail"},
		{name: "unavailable book", attempts: 1, err: fmt.Errorf("%w: no such book", models.ErrBookUnavailable), operation: "fail"},
		{name: "permanent error", attempts: 1, err: fmt.Errorf("%w: corrupted", models.ErrPermanent), operation: "fail"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			queue := newFakeQueue(claimedTask(KindIngest, 11, testCase.attempts))
			startRunner(t, queue, KindIngest, func(context.Context, models.BookID) error { return testCase.err })

			call := queue.waitSettled(t)
			if call.operation != testCase.operation || call.delay != testCase.delay {
				t.Fatalf("settled with %+v, want %s after %s", call, testCase.operation, testCase.delay)
			}
			if len(queue.submitted) != 0 {
				t.Fatalf("a failed task submitted %v", queue.submitted)
			}
		})
	}
}

func TestLostLeaseStopsTheWork(t *testing.T) {
	queue := newFakeQueue(claimedTask(KindIndex, 5, 1))
	queue.renewErr = ErrLeaseLost
	stopped := make(chan error, 1)
	startRunner(t, queue, KindIndex, func(ctx context.Context, _ models.BookID) error {
		<-ctx.Done()
		stopped <- ctx.Err()
		return ctx.Err()
	})

	select {
	case err := <-stopped:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("work stopped with %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the work kept running after the lease was lost")
	}
	if call := queue.waitSettled(t); call.operation == "complete" {
		t.Fatalf("a task whose lease was lost was completed: %+v", call)
	}
}

func TestShutdownHandsTheTaskBackAtOnce(t *testing.T) {
	queue := newFakeQueue(claimedTask(KindIngest, 7, 1))
	started := make(chan struct{})
	cancel := startRunner(t, queue, KindIngest, func(ctx context.Context, _ models.BookID) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	<-started
	cancel()

	if call := queue.waitSettled(t); call.operation != "retry" || call.delay != 0 {
		t.Fatalf("settled with %+v, want an immediate retry", call)
	}
}

func TestNewRunnerRejectsAnIncompleteConfig(t *testing.T) {
	valid := RunnerConfig{
		Queue: newFakeQueue(), Kind: KindIndex, Owner: "node-a", Handle: func(context.Context, models.BookID) error { return nil },
		Slots: 1, Lease: time.Second, PollInterval: time.Second, MaxAttempts: 1,
	}
	if _, err := NewRunner(valid); err != nil {
		t.Fatalf("NewRunner(valid) = %v", err)
	}
	broken := []func(*RunnerConfig){
		func(config *RunnerConfig) { config.Queue = nil },
		func(config *RunnerConfig) { config.Owner = "" },
		func(config *RunnerConfig) { config.Kind = "crawl" },
		func(config *RunnerConfig) { config.Slots = 0 },
		func(config *RunnerConfig) { config.Lease = 0 },
	}
	for index, breakConfig := range broken {
		config := valid
		breakConfig(&config)
		if _, err := NewRunner(config); err == nil {
			t.Errorf("broken config %d was accepted", index)
		}
	}
}

func TestPipelineOutcome(t *testing.T) {
	cases := map[Outcome]Pipeline{
		OutcomeIndexed:    {Ingest: Step{State: StateDone}, Index: Step{State: StateDone}},
		OutcomeFailed:     {Ingest: Step{State: StateFailed}},
		OutcomeInProgress: {Ingest: Step{State: StateDone}, Index: Step{State: StateClaimed}},
	}
	for want, pipeline := range cases {
		if got := pipeline.Outcome(); got != want {
			t.Errorf("%+v.Outcome() = %s, want %s", pipeline, got, want)
		}
	}
	if got := (Pipeline{Ingest: Step{State: StateDone}, Index: Step{State: StateFailed}}).Outcome(); got != OutcomeFailed {
		t.Errorf("failed index step gives %s, want failed", got)
	}
}

func TestHandlerContextCarriesTheTaskIdentity(t *testing.T) {
	queue := newFakeQueue(claimedTask(KindIndex, 84, 2))
	seen := make(chan string, 1)
	startRunner(t, queue, KindIndex, func(ctx context.Context, _ models.BookID) error {
		attrs := []string{}
		for _, attr := range logctx.From(ctx) {
			attrs = append(attrs, attr.String())
		}
		seen <- strings.Join(attrs, " ")
		return nil
	})

	queue.waitSettled(t)
	if got := <-seen; got != "task_id=index:84 book_id=84 token=2 attempt=2" {
		t.Fatalf("handler context carries %q, want the task's ID, book, token and attempt", got)
	}
}
