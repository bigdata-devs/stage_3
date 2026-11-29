package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"boogle-engine/internal/datalake"
	"boogle-engine/internal/indexing"
	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/ingestion"
	"boogle-engine/internal/objectstore"
)

const objectStoreCheckTimeout = 10 * time.Second

type bookLake interface {
	ingestion.BookStore
	indexing.BookSource
}

type openedLake struct {
	lake        bookLake
	snapshots   indexpublisher.SnapshotStore
	description string
	probe       func(ctx context.Context) error
}

func openBookLake(config workerConfig) (openedLake, error) {
	if config.objectStoreURL == "" {
		return openLocalLake(config)
	}
	return openObjectStore(config.objectStoreURL)
}

func openLocalLake(config workerConfig) (openedLake, error) {
	lake, err := datalake.New(config.datalakeDir, config.batchSize)
	if err != nil {
		return openedLake{}, err
	}
	probe := func(context.Context) error {
		_, err := os.Stat(config.datalakeDir)
		return err
	}
	return openedLake{lake: lake, description: config.datalakeDir, probe: probe}, nil
}

func openObjectStore(endpoint string) (openedLake, error) {
	store, err := objectstore.New(objectstore.ConfigFromEnvironment(endpoint))
	if err != nil {
		return openedLake{}, fmt.Errorf("configure object store: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), objectStoreCheckTimeout)
	defer cancel()
	if err := store.CheckBucket(ctx); err != nil {
		return openedLake{}, fmt.Errorf("connect to object store %s: %w", endpoint, err)
	}
	return openedLake{lake: store, snapshots: store, description: endpoint + " " + store.Describe(), probe: store.CheckBucket}, nil
}
