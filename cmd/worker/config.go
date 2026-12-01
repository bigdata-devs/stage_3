package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"boogle-engine/internal/crawler"
	"boogle-engine/internal/datalake"
	"boogle-engine/internal/ingestion"
)

const (
	defaultAddress              = ":7000"
	defaultRoles                = "ingestion,indexing,search"
	defaultDownloadWorkers      = 8
	defaultIngestTimeout        = 2 * time.Minute
	defaultRebuildTimeout       = 10 * time.Minute
	defaultMaxConcurrentUpdates = 8
	defaultTaskAttempts         = 5
	defaultTaskBackoff          = 2 * time.Second
	defaultPublishMaxWait       = 2 * time.Minute
	defaultSnapshotMaxLag       = 2 * time.Minute
)

type workerConfig struct {
	address        string
	node           string
	rawRoles       string
	roles          roleSet
	datalakeDir    string
	objectStoreURL string
	batchSize      int
	pprofAddress   string
	ingestion      ingestionConfig
	indexing       indexingConfig
	tasks          taskConfig
	discovery      discoveryConfig
	snapshot       snapshotConfig
	publishing     publishingConfig
}

type taskConfig struct {
	attempts int
	backoff  time.Duration
}

type ingestionConfig struct {
	baseURL        string
	requestTimeout time.Duration
	retry          ingestion.RetryPolicy
	limits         ingestion.Limits
}

type publishingConfig struct {
	quiet   time.Duration
	maxWait time.Duration
}

type indexingConfig struct {
	rebuildTimeout       time.Duration
	maxConcurrentUpdates int
}

func parseConfig(arguments []string) (workerConfig, error) {
	flags := flag.NewFlagSet("worker", flag.ContinueOnError)
	config := &workerConfig{}
	registerWorkerFlags(flags, config)
	registerIngestionFlags(flags, &config.ingestion)
	registerIndexingFlags(flags, &config.indexing)
	registerTaskFlags(flags, &config.tasks)
	registerDiscoveryFlags(flags, &config.discovery)
	registerSnapshotFlags(flags, &config.snapshot)
	registerPublishingFlags(flags, &config.publishing)
	if err := flags.Parse(arguments); err != nil {
		return workerConfig{}, err
	}
	roles, err := parseRoles(config.rawRoles)
	if err != nil {
		return workerConfig{}, fmt.Errorf("-roles: %w", err)
	}
	config.roles = roles
	if err := config.publishing.validate(); err != nil {
		return workerConfig{}, err
	}
	if err := config.snapshot.validate(); err != nil {
		return workerConfig{}, err
	}
	if config.discovery.agentURL != "" && config.discovery.advertise == "" {
		return workerConfig{}, errNoAdvertise
	}
	return *config, nil
}

func registerWorkerFlags(flags *flag.FlagSet, config *workerConfig) {
	flags.StringVar(&config.rawRoles, "roles", defaultRoles, "comma-separated roles this worker serves: ingestion, indexing, search")
	flags.StringVar(&config.node, "node", hostname(), "node identity written on every log line")
	flags.StringVar(&config.address, "addr", defaultAddress, "host:port the HTTP server listens on")
	flags.StringVar(&config.datalakeDir, "datalake", "datalake", "root folder of the local datalake, used when -object-store is empty")
	flags.StringVar(&config.objectStoreURL, "object-store", "",
		"base URL of the shared S3 book store (e.g. http://garage:3900); credentials come from OBJECT_STORE_ACCESS_KEY and OBJECT_STORE_SECRET_KEY")
	flags.IntVar(&config.batchSize, "batch-size", datalake.DefaultBatchSize, "book IDs per batch folder of the local datalake")
	flags.StringVar(&config.pprofAddress, "pprof", "", "host:port the net/http/pprof profiles are served on (empty disables profiling)")
}

func registerIngestionFlags(flags *flag.FlagSet, config *ingestionConfig) {
	flags.StringVar(&config.baseURL, "base-url", crawler.DefaultBaseURL, "ingestion: base URL of the Gutenberg mirror")
	flags.DurationVar(&config.requestTimeout, "timeout", crawler.DefaultRequestTimeout, "ingestion: time limit of one download attempt")
	flags.IntVar(&config.retry.MaxAttempts, "attempts", 3, "ingestion: download attempts per book on transient errors")
	flags.DurationVar(&config.retry.InitialBackoff, "backoff", time.Second, "ingestion: wait before the first retry (doubles each time)")
	flags.IntVar(&config.limits.MaxConcurrentDownloads, "workers", defaultDownloadWorkers, "ingestion: books downloaded at the same time")
	flags.DurationVar(&config.limits.Timeout, "ingest-timeout", defaultIngestTimeout,
		"ingestion: budget of one ingestion, queueing and retries included; keep it above attempts x timeout plus backoffs")
}

func registerIndexingFlags(flags *flag.FlagSet, config *indexingConfig) {
	flags.DurationVar(&config.rebuildTimeout, "rebuild-timeout", defaultRebuildTimeout, "indexing: maximum duration of one full rebuild")
	flags.IntVar(&config.maxConcurrentUpdates, "max-concurrent-updates", defaultMaxConcurrentUpdates,
		"indexing: maximum number of books indexed at the same time, from tasks and from POST /index/update each")
}

func registerTaskFlags(flags *flag.FlagSet, config *taskConfig) {
	flags.IntVar(&config.attempts, "task-attempts", defaultTaskAttempts, "tasks: claims of one task before it is marked failed")
	flags.DurationVar(&config.backoff, "task-backoff", defaultTaskBackoff, "tasks: wait before a failed task is offered again (doubles each time)")
}

func registerDiscoveryFlags(flags *flag.FlagSet, config *discoveryConfig) {
	flags.StringVar(&config.agentURL, "consul", "",
		"discovery: URL of the Consul agent on this machine (e.g. http://localhost:8500); empty disables registration")
	flags.StringVar(&config.advertise, "advertise", "",
		"discovery: host:port other machines reach this worker at; in the lab the host's LAN IP and the published port, "+
			"never a container IP; an empty host (:7003) takes this machine's first non-loopback IPv4, which only fits a single-host compose")
}

func registerSnapshotFlags(flags *flag.FlagSet, config *snapshotConfig) {
	flags.StringVar(&config.indexFile, "index-snapshot", "",
		"search: serve /search, /books/{id} and /search/filters from this index snapshot file, held in memory, "+
			"instead of the datamart, for tests (Design A, DECISIONS.md #25); empty uses -search-index")
	flags.StringVar(&config.exportFile, "export-snapshot", "",
		"write the published index version of the datamart to this snapshot file and exit without serving "+
			"(Design A, DECISIONS.md #25)")
	flags.StringVar(&config.searchIndex, "search-index", searchFromDatamart,
		"search: where /search, /books/{id} and /search/filters answer from: "+searchFromDatamart+" (the MongoDB datamart) or "+
			searchFromSnapshots+" (the latest snapshot published in -object-store, held in memory; Design A, DECISIONS.md #25)")
	flags.DurationVar(&config.maxLag, "snapshot-max-lag", defaultSnapshotMaxLag,
		"search with -search-index snapshots: how long the instance may stay behind the published snapshot for a failure "+
			"of its own before it stops being ready (T); longer than one 60s download attempt")
}

func registerPublishingFlags(flags *flag.FlagSet, config *publishingConfig) {
	flags.DurationVar(&config.quiet, "publish-quiet", 0,
		"indexing: publish a new index snapshot once no index task has finished for this long (X, Design A, DECISIONS.md #25); "+
			"0 turns automatic publication off; needs -object-store")
	flags.DurationVar(&config.maxWait, "publish-max-wait", defaultPublishMaxWait,
		"indexing: publish anyway once the oldest index update the snapshot misses is this old (T_max), "+
			"and offer a failed publication again after this long")
}

func (config publishingConfig) automatic() bool {
	return config.quiet > 0
}

func (config publishingConfig) validate() error {
	if config.quiet < 0 || config.maxWait <= 0 {
		return fmt.Errorf("-publish-quiet must not be negative and -publish-max-wait must be positive, got %s and %s",
			config.quiet, config.maxWait)
	}
	return nil
}

func hostname() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "unknown"
	}
	return name
}
