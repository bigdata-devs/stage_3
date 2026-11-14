package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"boogle-engine/internal/bookmirror"
	"boogle-engine/internal/corpus"
	"boogle-engine/internal/crawler"
	"boogle-engine/internal/models"
)

const (
	defaultMirrorDir     = "corpus/mirror"
	defaultManifestPath  = "corpus/manifest.csv"
	defaultSelectionPath = "corpus/selection.json"
	defaultCatalogPath   = "corpus/cache/pg_catalog.csv"
	defaultSmokeBookIDs  = "11,26,43,46,74,76,84,98,201,521,844,1080,1260,1342,1355,1400,1661,17489,1952,2701"
	defaultServeAddress  = ":8080"
	shutdownGracePeriod  = 10 * time.Second
)

type downloadConfig struct {
	sourceURL string
	timeout   time.Duration
	pacing    corpus.Pacing
}

func registerDownloadFlags(flags *flag.FlagSet, config *downloadConfig) {
	flags.StringVar(&config.sourceURL, "source", crawler.DefaultBaseURL, "Gutenberg cache base URL to download from")
	flags.DurationVar(&config.timeout, "timeout", 15*time.Minute, "time limit of one download, body included")
	flags.DurationVar(&config.pacing.Delay, "delay", 2*time.Second, "pause between two downloads (be polite to Gutenberg)")
	flags.IntVar(&config.pacing.Attempts, "attempts", 3, "download attempts per book on transient errors")
	flags.DurationVar(&config.pacing.InitialBackoff, "backoff", 5*time.Second, "wait before the first retry (doubles each time)")
}

func (config downloadConfig) newCollector(mirror corpus.Mirror) (*corpus.Collector, error) {
	source := crawler.NewGutenbergClient(config.sourceURL, config.timeout)
	return corpus.NewCollector(source, mirror, config.pacing, slog.Default())
}

type selectConfig struct {
	download      downloadConfig
	mirrorDir     string
	manifestPath  string
	selectionPath string
	catalogPath   string
	catalogURL    string
	smokeBookIDs  string
	plan          corpus.Plan
}

func runSelect(ctx context.Context, arguments []string) error {
	config, err := parseSelectConfig(arguments)
	if err != nil {
		return err
	}
	catalog, err := loadCatalog(ctx, config.catalogPath, config.catalogURL)
	if err != nil {
		return err
	}
	candidates, err := corpus.ReadTextBookIDs(bytes.NewReader(catalog))
	if err != nil {
		return err
	}
	manifest, err := selectManifest(ctx, config, candidates)
	if err != nil {
		return err
	}
	if err := writeManifest(config.manifestPath, manifest); err != nil {
		return err
	}
	return writeSelectionRecord(config.selectionPath, newSelectionRecord(config, catalog, len(candidates), manifest))
}

func parseSelectConfig(arguments []string) (selectConfig, error) {
	flags := flag.NewFlagSet("corpus select", flag.ContinueOnError)
	config := selectConfig{}
	registerDownloadFlags(flags, &config.download)
	flags.StringVar(&config.mirrorDir, "mirror", defaultMirrorDir, "mirror folder")
	flags.StringVar(&config.manifestPath, "manifest", defaultManifestPath, "manifest CSV to write")
	flags.StringVar(&config.selectionPath, "selection", defaultSelectionPath, "selection record JSON to write")
	flags.StringVar(&config.catalogPath, "catalog", defaultCatalogPath, "Gutenberg catalog CSV, downloaded when absent")
	flags.StringVar(&config.catalogURL, "catalog-url", corpus.DefaultCatalogURL, "where to download the catalog from")
	flags.StringVar(&config.smokeBookIDs, "smoke", defaultSmokeBookIDs, "comma-separated smoke book IDs")
	flags.Uint64Var(&config.plan.Seed, "seed", 2026, "seed that ranks the candidate books")
	flags.IntVar(&config.plan.BaseSize, "base", 1000, "books in the base set")
	flags.IntVar(&config.plan.UpdateSize, "update", 200, "books in the update set")
	if err := flags.Parse(arguments); err != nil {
		return selectConfig{}, err
	}
	smokeBookIDs, err := parseBookIDList(config.smokeBookIDs)
	config.plan.SmokeBookIDs = smokeBookIDs
	return config, err
}

func selectManifest(ctx context.Context, config selectConfig, candidates []models.BookID) (corpus.Manifest, error) {
	mirror, err := bookmirror.NewDirectory(config.mirrorDir)
	if err != nil {
		return nil, err
	}
	collector, err := config.download.newCollector(mirror)
	if err != nil {
		return nil, err
	}
	slog.Info("[CORPUS] selecting", "candidates", len(candidates), "seed", config.plan.Seed,
		"base", config.plan.BaseSize, "update", config.plan.UpdateSize, "source", config.download.sourceURL)
	return collector.Select(ctx, config.plan, candidates)
}

type storeConfig struct {
	download     downloadConfig
	mirrorDir    string
	manifestPath string
}

func newStoreFlags(name string, config *storeConfig) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.StringVar(&config.mirrorDir, "mirror", defaultMirrorDir, "mirror folder")
	flags.StringVar(&config.manifestPath, "manifest", defaultManifestPath, "manifest CSV to read")
	return flags
}

func runFetch(ctx context.Context, arguments []string) error {
	config := storeConfig{}
	flags := newStoreFlags("corpus fetch", &config)
	registerDownloadFlags(flags, &config.download)
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	manifest, mirror, err := openStore(config)
	if err != nil {
		return err
	}
	collector, err := config.download.newCollector(mirror)
	if err != nil {
		return err
	}
	problems, err := collector.Restore(ctx, manifest)
	if err != nil {
		return err
	}
	return reportProblems(manifest, problems)
}

func runVerify(_ context.Context, arguments []string) error {
	config := storeConfig{}
	if err := newStoreFlags("corpus verify", &config).Parse(arguments); err != nil {
		return err
	}
	manifest, mirror, err := openStore(config)
	if err != nil {
		return err
	}
	problems, err := corpus.Verify(mirror, manifest)
	if err != nil {
		return err
	}
	return reportProblems(manifest, problems)
}

func openStore(config storeConfig) (corpus.Manifest, bookmirror.Directory, error) {
	manifest, err := readManifest(config.manifestPath)
	if err != nil {
		return nil, bookmirror.Directory{}, err
	}
	mirror, err := bookmirror.NewDirectory(config.mirrorDir)
	return manifest, mirror, err
}

func reportProblems(manifest corpus.Manifest, problems []corpus.Problem) error {
	for _, problem := range problems {
		slog.Error("[CORPUS] book not usable", "set", problem.Entry.Set, "book_id", problem.Entry.BookID, "reason", problem.Reason)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d of %d manifest books are not in the mirror byte for byte", len(problems), len(manifest))
	}
	slog.Info("[CORPUS] mirror matches the manifest", "books", len(manifest), "bytes", totalBytes(manifest))
	return nil
}

func runServe(ctx context.Context, arguments []string) error {
	flags := flag.NewFlagSet("corpus serve", flag.ContinueOnError)
	mirrorDir := flags.String("mirror", defaultMirrorDir, "mirror folder to serve")
	address := flags.String("addr", defaultServeAddress, "host:port the HTTP server listens on")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	mirror, err := bookmirror.NewDirectory(*mirrorDir)
	if err != nil {
		return err
	}
	server := &http.Server{Addr: *address, Handler: mirror.Handler(), ReadHeaderTimeout: 10 * time.Second}
	slog.Info("[CORPUS] serving mirror", "addr", *address, "mirror", *mirrorDir)
	return serve(ctx, server)
}

func serve(ctx context.Context, server *http.Server) error {
	failures := make(chan error, 1)
	go func() { failures <- server.ListenAndServe() }()
	select {
	case err := <-failures:
		return err
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func readManifest(path string) (corpus.Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return corpus.ReadManifest(file)
}

func totalBytes(manifest corpus.Manifest) int64 {
	var total int64
	for _, entry := range manifest {
		total += entry.Bytes
	}
	return total
}
