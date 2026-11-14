package main

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g ingestion.go -d ./,../../internal/api/ingestionapi,../../internal/api -o ../../api/ingestion -t ingestion --instanceName ingestion

import (
	"log/slog"
	"net/http"

	_ "boogle-engine/api/ingestion"
	"boogle-engine/internal/api/ingestionapi"
	"boogle-engine/internal/crawler"
	"boogle-engine/internal/datalake"
	"boogle-engine/internal/ingestion"
)

// @title				Boogle Engine Ingestion API
// @version			1.0.0
// @description		Internal API of the ingestion role of a Boogle Engine worker. Provider: any worker started with the ingestion role.
// @description		Intended consumer: the Control Module, which orchestrates ingestion, indexing and publication.
// @description		It is not part of the front-end contract.
// @BasePath			/
// @schemes			http
// @tag.name			ingestion
// @tag.description	Internal API. Provider: ingestion role. Consumer: Control Module.
func mountIngestion(router *http.ServeMux, config workerConfig, _ datamartConnection) error {
	handler, err := buildIngestionHandler(config)
	if err != nil {
		return err
	}
	handler.RegisterRoutes(router)
	mountSwagger(router, ingestionRole)
	slog.Info("[INGESTION] role ready",
		"datalake", config.datalakeDir,
		"download_workers", config.ingestion.limits.MaxConcurrentDownloads,
		"ingest_timeout", config.ingestion.limits.Timeout,
		"source", config.ingestion.baseURL,
	)
	return nil
}

func buildIngestionHandler(config workerConfig) (ingestionapi.IngestionHandler, error) {
	lake, err := datalake.New(config.datalakeDir, config.batchSize)
	if err != nil {
		return ingestionapi.IngestionHandler{}, err
	}
	client := crawler.NewGutenbergClient(config.ingestion.baseURL, config.ingestion.requestTimeout)
	ports := ingestion.Ports{Fetcher: client, Store: lake}
	service, err := ingestion.NewService(ports, config.ingestion.retry, config.ingestion.limits)
	if err != nil {
		return ingestionapi.IngestionHandler{}, err
	}
	return ingestionapi.NewIngestionHandler(service, service)
}
