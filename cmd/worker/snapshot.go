package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"boogle-engine/internal/health"
	"boogle-engine/internal/memindex"
	"boogle-engine/internal/mongodb"
)

const (
	searchFromDatamart  = "datamart"
	searchFromSnapshots = "snapshots"
)

type snapshotConfig struct {
	indexFile   string
	exportFile  string
	searchIndex string
	maxLag      time.Duration
}

func (config snapshotConfig) followsPublished() bool {
	return config.searchIndex == searchFromSnapshots
}

func (config snapshotConfig) validate() error {
	if config.searchIndex != searchFromDatamart && config.searchIndex != searchFromSnapshots {
		return fmt.Errorf("-search-index must be %q or %q, got %q", searchFromDatamart, searchFromSnapshots, config.searchIndex)
	}
	if config.followsPublished() && config.indexFile != "" {
		return fmt.Errorf("-search-index %s and -index-snapshot exclude each other: pick one index source", searchFromSnapshots)
	}
	return nil
}

func exportSnapshot(path string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	datamart, err := openDatamart()
	if err != nil {
		return err
	}
	defer datamart.close()
	started := time.Now()
	snapshot, err := mongodb.NewDatamartReader(datamart.client).ExportPublishedSnapshot(ctx)
	if err != nil {
		return fmt.Errorf("export the published index: %w", err)
	}
	return writeSnapshot(ctx, path, snapshot, time.Since(started))
}

func writeSnapshot(ctx context.Context, path string, snapshot memindex.Snapshot, readTime time.Duration) error {
	started := time.Now()
	info, err := memindex.WriteFile(path, snapshot)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "[SNAPSHOT] published index exported", "file", path, "index_version", snapshot.IndexVersion,
		"books", len(snapshot.Books), "terms", len(snapshot.Terms), "postings", snapshot.PostingCount(),
		"bytes", info.Bytes, "sha256", info.SHA256,
		"read_ms", readTime.Milliseconds(), "write_ms", time.Since(started).Milliseconds())
	return nil
}

func loadIndexSnapshot(path string) (*memindex.Index, error) {
	heapBefore := heapInUse()
	started := time.Now()
	index, info, err := readIndex(path)
	if err != nil {
		return nil, err
	}
	slog.Info("[SEARCH] index snapshot loaded", "file", path, "index_version", index.Version(),
		"books", index.BookCount(), "terms", index.TermCount(), "postings", index.PostingCount(),
		"bytes", info.Bytes, "sha256", info.SHA256,
		"load_ms", time.Since(started).Milliseconds(), "heap_bytes", heapInUse()-heapBefore)
	return index, nil
}

func readIndex(path string) (*memindex.Index, memindex.FileInfo, error) {
	snapshot, info, err := memindex.ReadFile(path)
	if err != nil {
		return nil, memindex.FileInfo{}, fmt.Errorf("load the index snapshot: %w", err)
	}
	return memindex.New(snapshot), info, nil
}

func heapInUse() int64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return int64(stats.HeapAlloc)
}

func indexSnapshotCheck(index *memindex.Index, path string) health.Check {
	return health.Check{Name: "index_snapshot", Probe: func(context.Context) (string, error) {
		return fmt.Sprintf("version %d loaded from %s", index.Version(), path), nil
	}}
}
