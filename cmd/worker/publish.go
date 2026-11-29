package main

import (
	"log/slog"
	"os"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/tasks"
)

func mountPublishing(parts *workerParts, config workerConfig, opened openedLake, client mongodb.Client) error {
	if opened.snapshots == nil {
		slog.Info("[PUBLISH] publish tasks disabled: index snapshots need the shared object store (-object-store)")
		return nil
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
	parts.runners = append(parts.runners, runner)
	slog.Info("[PUBLISH] publish tasks enabled", "work_dir", os.TempDir())
	return nil
}
