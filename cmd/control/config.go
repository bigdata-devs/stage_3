package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"boogle-engine/internal/models"
)

const (
	defaultIngestionURL = "http://localhost:7001"
	defaultSearchURL    = "http://localhost:7003"
	defaultTimeout      = 30 * time.Second
	defaultWaitTimeout  = 30 * time.Minute
	defaultWorkloadPath = "/usr/share/boogle/workload.json"
)

type controlConfig struct {
	ingestionURL   string
	searchURL      string
	requestTimeout time.Duration
	waitTimeout    time.Duration
	discover       bool
	retryFailed    bool
	verify         bool
	publish        bool
	checkQueries   string
	batch          string
	hold           time.Duration
	submitAt       string
	submitTime     time.Time
	workloadPath   string
	consulURL      string
	reconcile      bool
	objectStoreURL string
	bookIDs        []models.BookID
}

func parseConfig(arguments []string) (controlConfig, error) {
	flags := flag.NewFlagSet("control", flag.ContinueOnError)
	config := registerControlFlags(flags)
	selection := registerSelectionFlags(flags)
	if err := flags.Parse(arguments); err != nil {
		return controlConfig{}, err
	}
	if config.requestTimeout <= 0 || config.waitTimeout <= 0 {
		return controlConfig{}, fmt.Errorf("timeouts must be positive, got -timeout %s and -wait-timeout %s", config.requestTimeout, config.waitTimeout)
	}
	if config.verify || config.checkQueries != "" {
		return verifyConfig(*config)
	}
	if config.batch != "" {
		return batchConfig(*config)
	}
	if config.reconcile {
		return reconcileConfig(*config)
	}
	if config.publish {
		config.bookIDs = []models.BookID{}
		return *config, nil
	}
	bookIDs, err := selection.bookIDs(config.retryFailed)
	if err != nil {
		return controlConfig{}, err
	}
	config.bookIDs = bookIDs
	config.discover = selection.discover
	return *config, nil
}

func verifyConfig(config controlConfig) (controlConfig, error) {
	if config.searchURL == "" {
		return controlConfig{}, errors.New("-verify and -check-queries require -search-url or SEARCH_URL")
	}
	config.bookIDs = []models.BookID{}
	return config, nil
}

func batchConfig(config controlConfig) (controlConfig, error) {
	if config.consulURL == "" {
		return controlConfig{}, errors.New("-batch requires -consul or CONSUL_URL: the probe asks Consul for the ready search instances")
	}
	if config.hold < 0 || config.hold >= config.waitTimeout {
		return controlConfig{}, fmt.Errorf("-hold %s must be zero or more and shorter than -wait-timeout %s", config.hold, config.waitTimeout)
	}
	if config.submitAt != "" {
		submitTime, err := time.Parse(time.RFC3339Nano, config.submitAt)
		if err != nil {
			return controlConfig{}, fmt.Errorf("-submit-at %q is not an RFC 3339 time such as 2026-12-10T09:01:59Z", config.submitAt)
		}
		config.submitTime = submitTime
	}
	config.bookIDs = []models.BookID{}
	return config, nil
}

func reconcileConfig(config controlConfig) (controlConfig, error) {
	if config.consulURL == "" || config.objectStoreURL == "" || config.searchURL == "" {
		return controlConfig{}, errors.New("-reconcile requires -consul, -object-store and -search-url (or CONSUL_URL, " +
			"OBJECT_STORE_URL and SEARCH_URL)")
	}
	config.bookIDs = []models.BookID{}
	return config, nil
}

func registerControlFlags(flags *flag.FlagSet) *controlConfig {
	config := &controlConfig{}
	flags.StringVar(&config.ingestionURL, "ingestion-url", envOr("INGESTION_URL", defaultIngestionURL),
		"base URL of an ingestion worker (env INGESTION_URL, only used by -discover)")
	flags.StringVar(&config.searchURL, "search-url", envOr("SEARCH_URL", defaultSearchURL),
		"base URL of the search API (env SEARCH_URL, only used by -verify, -check-queries and -reconcile)")
	flags.DurationVar(&config.requestTimeout, "timeout", defaultTimeout, "time limit of one HTTP call to a worker")
	flags.DurationVar(&config.waitTimeout, "wait-timeout", defaultWaitTimeout,
		"how long to wait for every book to be indexed or failed; the tasks go on without the control module")
	flags.BoolVar(&config.retryFailed, "retry-failed", false, "offer every failed task again and wait for those books too")
	flags.BoolVar(&config.verify, "verify", false,
		"check that every book whose index task is done is published by search (requires -search-url)")
	flags.BoolVar(&config.publish, "publish", false,
		"submit the next index snapshot publication (Design A, DECISIONS.md #25) and wait until a worker with the "+
			"indexing role and the shared object store finishes it, at most -wait-timeout")
	flags.StringVar(&config.checkQueries, "check-queries", "",
		"expected-results file (corpus expect): send each query to -search-url and compare the answers; "+
			"the images carry corpus/expected/ in /usr/share/boogle/expected")
	flags.StringVar(&config.batch, "batch", "",
		"submit this update batch of -workload and measure when every ready search instance returns each book "+
			"(DECISIONS.md #28); requires -consul")
	flags.DurationVar(&config.hold, "hold", 0,
		"with -batch, keep watching the ready search instances until this long after the submission, even once every "+
			"book is visible, so a fault run logs every change of the routing pool")
	flags.StringVar(&config.submitAt, "submit-at", "",
		"with -batch, submit it at this RFC 3339 time (e.g. 2026-12-10T09:01:59Z) instead of at once, so a fault "+
			"run submits it just before the kill whatever control takes to start")
	flags.StringVar(&config.workloadPath, "workload", envOr("WORKLOAD_FILE", defaultWorkloadPath),
		"benchmark workload file (corpus workload, env WORKLOAD_FILE); the images carry corpus/workload.json")
	flags.StringVar(&config.consulURL, "consul", envOr("CONSUL_URL", ""),
		"URL of a Consul agent (env CONSUL_URL, only used by -batch and -reconcile), e.g. http://consul:8500")
	flags.BoolVar(&config.reconcile, "reconcile", false,
		"check that every book the task list acknowledges is stored intact, published and returned by every ready "+
			"search instance (DECISIONS.md #28); requires -consul, -object-store and -search-url")
	flags.StringVar(&config.objectStoreURL, "object-store", envOr("OBJECT_STORE_URL", ""),
		"S3 API of the shared book store (env OBJECT_STORE_URL, only used by -reconcile), e.g. http://garage:3900; "+
			"credentials from OBJECT_STORE_ACCESS_KEY and OBJECT_STORE_SECRET_KEY")
	return config
}

type bookSelection struct {
	rawIDs   string
	firstID  int
	lastID   int
	discover bool
}

func registerSelectionFlags(flags *flag.FlagSet) *bookSelection {
	selection := &bookSelection{}
	flags.StringVar(&selection.rawIDs, "ids", "", "comma-separated book IDs, e.g. 1342,84,11")
	flags.IntVar(&selection.firstID, "from", 0, "first book ID of an inclusive range (use with -to)")
	flags.IntVar(&selection.lastID, "to", 0, "last book ID of an inclusive range (use with -from)")
	flags.BoolVar(&selection.discover, "discover", false,
		"add every complete book of the datalake reported by GET /ingest/list")
	return selection
}

func (selection bookSelection) bookIDs(retryFailed bool) ([]models.BookID, error) {
	listedIDs, err := parseBookIDList(selection.rawIDs)
	if err != nil {
		return []models.BookID{}, err
	}
	rangeIDs, err := bookIDRange(selection.firstID, selection.lastID)
	if err != nil {
		return []models.BookID{}, err
	}
	bookIDs := append(listedIDs, rangeIDs...)
	if len(bookIDs) == 0 && !selection.discover && !retryFailed {
		return []models.BookID{}, errors.New("no book IDs given: use -ids and/or -from/-to, -discover or -retry-failed")
	}
	return bookIDs, nil
}

func parseBookIDList(rawIDs string) ([]models.BookID, error) {
	bookIDs := []models.BookID{}
	for _, rawID := range strings.Split(rawIDs, ",") {
		if strings.TrimSpace(rawID) == "" {
			continue
		}
		bookID, err := models.ParseBookID(rawID)
		if err != nil {
			return []models.BookID{}, err
		}
		bookIDs = append(bookIDs, bookID)
	}
	return bookIDs, nil
}

func bookIDRange(firstID int, lastID int) ([]models.BookID, error) {
	if firstID == 0 && lastID == 0 {
		return []models.BookID{}, nil
	}
	if firstID < 1 || lastID < firstID {
		return []models.BookID{}, fmt.Errorf("invalid range -from %d -to %d: need 1 <= from <= to", firstID, lastID)
	}
	bookIDs := make([]models.BookID, 0, lastID-firstID+1)
	for bookID := firstID; bookID <= lastID; bookID++ {
		bookIDs = append(bookIDs, models.BookID(bookID))
	}
	return bookIDs, nil
}

func envOr(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
