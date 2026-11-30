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
	router *http.ServeMux
	loops  []backgroundLoop
	health *health.Handler
}

type backgroundLoop interface {
	Run(ctx context.Context)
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

func startLoops(ctx context.Context, loops []backgroundLoop) func() {
	loopsCtx, cancel := context.WithCancel(ctx)
	var group sync.WaitGroup
	for _, loop := range loops {
		group.Go(func() { loop.Run(loopsCtx) })
	}
	return func() {
		cancel()
		group.Wait()
	}
}
