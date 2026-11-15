package main

import (
	"context"
	"strconv"

	"boogle-engine/internal/health"
	"boogle-engine/internal/mongodb"
)

func datamartCheck(client mongodb.Client) health.Check {
	return health.Check{Name: "datamart", Probe: func(ctx context.Context) (string, error) {
		return client.Describe(), client.Ping(ctx, health.DefaultProbeBudget)
	}}
}

func publishedIndexCheck(client mongodb.Client) health.Check {
	return health.Check{Name: "published_index", Probe: func(ctx context.Context) (string, error) {
		version, err := client.CheckPublishedIndex(ctx)
		return "version " + strconv.Itoa(version), err
	}}
}

func bookStoreCheck(opened openedLake) health.Check {
	return health.Check{Name: "book_store", Probe: func(ctx context.Context) (string, error) {
		return opened.description, opened.probe(ctx)
	}}
}
