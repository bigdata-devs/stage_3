package main

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g indexing.go -d ./,../../internal/api/indexingapi,../../internal/api -o ../../api/indexing -t indexing --instanceName indexing

import (
	"log/slog"

	_ "boogle-engine/api/indexing"
	"boogle-engine/internal/api/indexingapi"
	"boogle-engine/internal/indexing"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/tasks"
)

// @title				Boogle Engine Indexing API
// @version			1.0.0
// @description		Internal API of the indexing role of a Boogle Engine worker. Provider: any worker started with the indexing role.
// @description		Intended consumers: operators and scripts for one-off requests; the indexing workers take their regular work from the shared task list.
// @description		It is not part of the front-end contract.
// @BasePath			/
// @schemes			http
// @tag.name			indexing
// @tag.description	Internal API. Provider: indexing role. Consumers: operators and scripts.
func mountIndexing(parts *workerParts, config workerConfig, datamart datamartConnection) error {
	client, err := datamart.mongo()
	if err != nil {
		return err
	}
	opened, err := openBookLake(config)
	if err != nil {
		return err
	}
	handler, runner, err := buildIndexing(config, opened.lake, client)
	if err != nil {
		return err
	}
	if err := parts.health.Add(string(indexingRole), datamartCheck(client), bookStoreCheck(opened)); err != nil {
		return err
	}
	handler.RegisterRoutes(parts.router)
	parts.runners = append(parts.runners, runner)
	if err := mountPublishing(parts, config, opened, client); err != nil {
		return err
	}
	mountSwagger(parts.router, indexingRole)
	slog.Info("[INDEXING] role ready",
		"datalake", opened.description,
		"rebuild_timeout", config.indexing.rebuildTimeout,
		"max_concurrent_updates", config.indexing.maxConcurrentUpdates,
	)
	return nil
}

func buildIndexing(config workerConfig, lake indexing.BookSource, client mongodb.Client) (indexingapi.IndexingHandler, tasks.Runner, error) {
	service, err := newIndexingService(lake, client)
	if err != nil {
		return indexingapi.IndexingHandler{}, tasks.Runner{}, err
	}
	handler, err := indexingapi.NewIndexingHandler(service, config.indexing.rebuildTimeout, config.indexing.maxConcurrentUpdates)
	if err != nil {
		return indexingapi.IndexingHandler{}, tasks.Runner{}, err
	}
	work := taskWork{kind: tasks.KindIndex, slots: config.indexing.maxConcurrentUpdates, handle: service.IndexBook}
	runner, err := newTaskRunner(config, client, work)
	return handler, runner, err
}

func newIndexingService(lake indexing.BookSource, client mongodb.Client) (*indexing.Service, error) {
	return indexing.NewService(indexing.Ports{
		Source:  lake,
		Writer:  mongodb.NewBookIndexer(client),
		Locker:  mongodb.NewRebuildLocker(client),
		Metrics: mongodb.NewDatamartReader(client),
	})
}
