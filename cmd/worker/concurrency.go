package main

import (
	"context"
	"log/slog"
	"runtime"
)

func logConcurrency(ctx context.Context, config workerConfig) {
	slog.InfoContext(ctx, "[WORKER] concurrency", concurrencyAttributes(config)...)
}

func concurrencyAttributes(config workerConfig) []any {
	return []any{
		"ingest_workers", config.ingestion.limits.MaxConcurrentDownloads,
		"max_concurrent_updates", config.indexing.maxConcurrentUpdates,
		"gomaxprocs", runtime.GOMAXPROCS(0),
		"num_cpu", runtime.NumCPU(),
	}
}
