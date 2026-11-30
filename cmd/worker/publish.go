package main

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/tasks"
)

const publishCheckInterval = 2 * time.Second

var errPublishNeedsObjectStore = errors.New("-publish-quiet needs the shared object store (-object-store) to publish index snapshots to")

func mountPublishing(parts *workerParts, config workerConfig, opened openedLake, client mongodb.Client) error {
	if opened.snapshots == nil {
		return refusePublishing(config.publishing)
	}
	pointer := mongodb.NewSnapshotPointer(client)
	publisher, err := indexpublisher.NewPublisher(mongodb.NewDatamartReader(client), opened.snapshots, pointer, pointer, os.TempDir())
	if err != nil {
		return err
	}
	runner, err := newTaskRunner(config, client, taskWork{kind: tasks.KindPublish, slots: 1, handle: publisher.PublishTask})
	if err != nil {
		return err
	}
	parts.loops = append(parts.loops, runner)
	slog.Info("[PUBLISH] publish tasks enabled", "work_dir", os.TempDir())
	return mountPublicationRule(parts, config.publishing, pointer, client)
}

func refusePublishing(config publishingConfig) error {
	if config.automatic() {
		return errPublishNeedsObjectStore
	}
	slog.Info("[PUBLISH] publish tasks disabled: index snapshots need the shared object store (-object-store)")
	return nil
}

func mountPublicationRule(parts *workerParts, config publishingConfig, pointer mongodb.SnapshotPointer, client mongodb.Client) error {
	if !config.automatic() {
		slog.Info("[PUBLISH] automatic publication off (-publish-quiet 0)")
		return nil
	}
	queue := mongodb.NewTaskQueue(client)
	ports := indexpublisher.SchedulerPorts{Pointer: pointer, Clock: pointer, Activity: queue, Versions: client, Queue: queue}
	rule := indexpublisher.Rule{Quiet: config.quiet, MaxWait: config.maxWait}
	scheduler, err := indexpublisher.NewScheduler(ports, rule, publishCheckInterval)
	if err != nil {
		return err
	}
	parts.loops = append(parts.loops, scheduler)
	slog.Info("[PUBLISH] automatic publication on", "quiet", config.quiet, "max_wait", config.maxWait, "check_every", publishCheckInterval)
	return nil
}
