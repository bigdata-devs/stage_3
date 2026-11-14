package main

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g indexing.go -d ./,../../internal/api/indexingapi,../../internal/api -o ../../api/indexing -t indexing --instanceName indexing

import (
	"log/slog"
	"net/http"

	_ "boogle-engine/api/indexing"
	"boogle-engine/internal/api/indexingapi"
	"boogle-engine/internal/datalake"
	"boogle-engine/internal/indexing"
	"boogle-engine/internal/mongodb"
)

// @title				Boogle Engine Indexing API
// @version			1.0.0
// @description		Internal API of the indexing role of a Boogle Engine worker. Provider: any worker started with the indexing role.
// @description		Intended consumer: the Control Module, which orchestrates ingestion, indexing and publication.
// @description		It is not part of the front-end contract.
// @BasePath			/
// @schemes			http
// @tag.name			indexing
// @tag.description	Internal API. Provider: indexing role. Consumer: Control Module.
func mountIndexing(router *http.ServeMux, config workerConfig, datamart datamartConnection) error {
	client, err := datamart.mongo()
	if err != nil {
		return err
	}
	handler, err := buildIndexingHandler(config, client)
	if err != nil {
		return err
	}
	handler.RegisterRoutes(router)
	mountSwagger(router, indexingRole)
	slog.Info("[INDEXING] role ready",
		"datalake", config.datalakeDir,
		"rebuild_timeout", config.indexing.rebuildTimeout,
		"max_concurrent_updates", config.indexing.maxConcurrentUpdates,
	)
	return nil
}

func buildIndexingHandler(config workerConfig, client mongodb.Client) (indexingapi.IndexingHandler, error) {
	lake, err := datalake.New(config.datalakeDir, config.batchSize)
	if err != nil {
		return indexingapi.IndexingHandler{}, err
	}
	service, err := newIndexingService(lake, client)
	if err != nil {
		return indexingapi.IndexingHandler{}, err
	}
	return indexingapi.NewIndexingHandler(service, config.indexing.rebuildTimeout, config.indexing.maxConcurrentUpdates)
}

func newIndexingService(lake datalake.Datalake, client mongodb.Client) (*indexing.Service, error) {
	return indexing.NewService(indexing.Ports{
		Source:  lake,
		Writer:  mongodb.NewBookIndexer(client),
		Locker:  mongodb.NewRebuildLocker(client),
		Metrics: mongodb.NewDatamartReader(client),
	})
}
