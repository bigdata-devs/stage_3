package tasks

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"boogle-engine/internal/logctx"
	"boogle-engine/internal/models"
)

const settleTimeout = 10 * time.Second

var ErrMissingPort = errors.New("task runner needs a queue, a handler and an owner")

// RunnerConfig configures the loops that pull tasks of one kind. Slots is how many tasks run at
// once; a failed task is retried after Backoff, doubled on every attempt, until MaxAttempts.
type RunnerConfig struct {
	Queue        Queue
	Kind         Kind
	Owner        string
	Handle       Handler
	Slots        int
	Lease        time.Duration
	PollInterval time.Duration
	MaxAttempts  int
	Backoff      time.Duration
}

// Runner pulls tasks of one kind from the queue and runs them. When an ingest task succeeds it
// submits the book's index task before reporting completion.
type Runner struct {
	config RunnerConfig
}

func NewRunner(config RunnerConfig) (Runner, error) {
	if config.Queue == nil || config.Handle == nil || config.Owner == "" {
		return Runner{}, ErrMissingPort
	}
	if config.Kind != KindIngest && config.Kind != KindIndex && config.Kind != KindPublish {
		return Runner{}, fmt.Errorf("unknown task kind %q", config.Kind)
	}
	if config.Slots < 1 || config.MaxAttempts < 1 {
		return Runner{}, fmt.Errorf("slots and max attempts must be positive, got %d and %d", config.Slots, config.MaxAttempts)
	}
	if config.Lease <= 0 || config.PollInterval <= 0 || config.Backoff < 0 {
		return Runner{}, errors.New("lease and poll interval must be positive and backoff not negative")
	}
	return Runner{config: config}, nil
}

// Run pulls and runs tasks until ctx is cancelled, then hands back any task it was running.
func (runner Runner) Run(ctx context.Context) {
	var group sync.WaitGroup
	for range runner.config.Slots {
		group.Go(func() { runner.loop(ctx) })
	}
	group.Wait()
}

func (runner Runner) loop(ctx context.Context) {
	for ctx.Err() == nil {
		task, claimed, err := runner.config.Queue.Claim(ctx, runner.config.Kind, runner.config.Owner, runner.config.Lease)
		if err != nil && ctx.Err() == nil {
			slog.Warn("[TASKS] claim failed", "kind", runner.config.Kind, "error", err)
		}
		if err != nil || !claimed {
			pause(ctx, runner.config.PollInterval)
			continue
		}
		runner.process(ctx, task)
	}
}

func (runner Runner) process(ctx context.Context, task Task) {
	ctx = logctx.With(ctx, "task_id", task.ID, subjectKey(task.Kind), task.BookID, "token", task.Token, "attempt", task.Attempts)
	slog.InfoContext(ctx, "[TASKS] task claimed")
	startedAt := time.Now()
	workCtx, cancelWork := context.WithCancel(ctx)
	renewed := runner.keepLease(workCtx, cancelWork, task)
	err := runner.work(workCtx, task)
	cancelWork()
	<-renewed
	runner.settle(ctx, task, err, time.Since(startedAt).Round(time.Millisecond))
}

func (runner Runner) work(ctx context.Context, task Task) error {
	if err := runner.config.Handle(ctx, task.BookID); err != nil {
		return err
	}
	next, chained := nextKind(task.Kind)
	if !chained {
		return nil
	}
	if _, err := runner.config.Queue.Submit(ctx, next, []models.BookID{task.BookID}); err != nil {
		return fmt.Errorf("submit %s task of book %d: %w", next, task.BookID, err)
	}
	return nil
}

func (runner Runner) keepLease(ctx context.Context, cancelWork context.CancelFunc, task Task) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(runner.config.Lease / 3)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if runner.renew(ctx, task) {
					cancelWork()
					return
				}
			}
		}
	}()
	return done
}

func (runner Runner) renew(ctx context.Context, task Task) bool {
	err := runner.config.Queue.Renew(ctx, task, runner.config.Lease)
	if errors.Is(err, ErrLeaseLost) {
		slog.WarnContext(ctx, "[TASKS] lease lost, abandoning the task")
		return true
	}
	if err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "[TASKS] lease renewal failed", "error", err)
	}
	return false
}

func (runner Runner) settle(ctx context.Context, task Task, workErr error, duration time.Duration) {
	settleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	queue := runner.config.Queue
	switch {
	case workErr == nil:
		report(settleCtx, "task done", queue.Complete(settleCtx, task), "duration", duration)
	case ctx.Err() != nil:
		report(settleCtx, "task handed back on shutdown", queue.Retry(settleCtx, task, "worker stopped", 0), "duration", duration, "error", workErr)
	case isPermanent(workErr) || task.Attempts >= runner.config.MaxAttempts:
		report(settleCtx, "task failed", queue.Fail(settleCtx, task, workErr.Error()), "duration", duration, "error", workErr)
	default:
		delay := runner.config.Backoff << (task.Attempts - 1)
		report(settleCtx, "task will be retried", queue.Retry(settleCtx, task, workErr.Error(), delay),
			"duration", duration, "error", workErr, "retry_in", delay)
	}
}

func report(ctx context.Context, outcome string, err error, args ...any) {
	if errors.Is(err, ErrLeaseLost) {
		slog.WarnContext(ctx, "[TASKS] result discarded: the task was claimed again", append(args, "outcome", outcome)...)
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "[TASKS] could not record the task result", append(args, "outcome", outcome, "store_error", err)...)
		return
	}
	slog.InfoContext(ctx, "[TASKS] "+outcome, args...)
}

func subjectKey(kind Kind) string {
	if kind == KindPublish {
		return "snapshot_sequence"
	}
	return "book_id"
}

func isPermanent(err error) bool {
	return errors.Is(err, models.ErrBookUnavailable) || errors.Is(err, models.ErrPermanent)
}

func pause(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}
