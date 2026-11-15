package main

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g ingestion.go -d ./,../../internal/api/ingestionapi,../../internal/api -o ../../api/ingestion -t ingestion --instanceName ingestion

import (
	"log/slog"

	_ "boogle-engine/api/ingestion"
	"boogle-engine/internal/api/ingestionapi"
	"boogle-engine/internal/crawler"
	"boogle-engine/internal/ingestion"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/tasks"
)

// @title				Boogle Engine Ingestion API
// @version			1.0.0
// @description		Internal API of the ingestion role of a Boogle Engine worker. Provider: any worker started with the ingestion role.
// @description		Intended consumers: operators and scripts for one-off requests, and the Control Module for its -discover listing; the ingestion workers take their regular work from the shared task list.
// @description		It is not part of the front-end contract.
// @BasePath			/
// @schemes			http
// @tag.name			ingestion
// @tag.description	Internal API. Provider: ingestion role. Consumers: operators, scripts, Control Module.
func mountIngestion(parts *workerParts, config workerConfig, datamart datamartConnection) error {
	opened, err := openBookLake(config)
	if err != nil {
		return err
	}
	client, err := datamart.mongo()
	if err != nil {
		return err
	}
	handler, runner, err := buildIngestion(config, opened.lake, client)
	if err != nil {
		return err
	}
	if err := parts.health.Add(string(ingestionRole), datamartCheck(client), bookStoreCheck(opened)); err != nil {
		return err
	}
	handler.RegisterRoutes(parts.router)
	parts.runners = append(parts.runners, runner)
	mountSwagger(parts.router, ingestionRole)
	slog.Info("[INGESTION] role ready",
		"datalake", opened.description,
		"download_workers", config.ingestion.limits.MaxConcurrentDownloads,
		"ingest_timeout", config.ingestion.limits.Timeout,
		"source", config.ingestion.baseURL,
	)
	return nil
}

func buildIngestion(config workerConfig, lake ingestion.BookStore, client mongodb.Client) (ingestionapi.IngestionHandler, tasks.Runner, error) {
	fetcher := crawler.NewGutenbergClient(config.ingestion.baseURL, config.ingestion.requestTimeout)
	service, err := ingestion.NewService(ingestion.Ports{Fetcher: fetcher, Store: lake}, config.ingestion.retry, config.ingestion.limits)
	if err != nil {
		return ingestionapi.IngestionHandler{}, tasks.Runner{}, err
	}
	handler, err := ingestionapi.NewIngestionHandler(service, service)
	if err != nil {
		return ingestionapi.IngestionHandler{}, tasks.Runner{}, err
	}
	work := taskWork{kind: tasks.KindIngest, slots: config.ingestion.limits.MaxConcurrentDownloads, handle: service.IngestBook}
	runner, err := newTaskRunner(config, client, work)
	return handler, runner, err
}
