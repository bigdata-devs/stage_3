package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	"boogle-engine/internal/health"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/tasks"
)

const (
	taskLease        = 30 * time.Second
	taskPollInterval = 500 * time.Millisecond
)

type workerParts struct {
	router  *http.ServeMux
	runners []tasks.Runner
	health  *health.Handler
}

type taskWork struct {
	kind   tasks.Kind
	slots  int
	handle tasks.Handler
}

func newTaskRunner(config workerConfig, client mongodb.Client, work taskWork) (tasks.Runner, error) {
	return tasks.NewRunner(tasks.RunnerConfig{
		Queue:        mongodb.NewTaskQueue(client),
		Kind:         work.kind,
		Owner:        config.node,
		Handle:       work.handle,
		Slots:        work.slots,
		Lease:        taskLease,
		PollInterval: taskPollInterval,
		MaxAttempts:  config.tasks.attempts,
		Backoff:      config.tasks.backoff,
	})
}

func startRunners(ctx context.Context, runners []tasks.Runner) func() {
	runnersCtx, cancel := context.WithCancel(ctx)
	var group sync.WaitGroup
	for _, runner := range runners {
		group.Go(func() { runner.Run(runnersCtx) })
	}
	return func() {
		cancel()
		group.Wait()
	}
}
