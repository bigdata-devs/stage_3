package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"time"

	"boogle-engine/internal/consul"
	"boogle-engine/internal/control"
	"boogle-engine/internal/control/httpclient"
	"boogle-engine/internal/models"
	"boogle-engine/internal/mongodb"
)

const (
	searchServiceName       = "boogle-search"
	probeInterval           = 250 * time.Millisecond
	probeQueriesPerInstance = 4
)

type workloadFile struct {
	ProbeLimit int `json:"probe_limit"`
	Probes     []struct {
		BookID   models.BookID `json:"book_id"`
		Word     string        `json:"word"`
		Postings int           `json:"postings"`
	} `json:"probes"`
	Batches []struct {
		Name    string          `json:"name"`
		BookIDs []models.BookID `json:"book_ids"`
	} `json:"batches"`
	Digests []struct {
		BookID models.BookID `json:"book_id"`
		models.BookDigest
	} `json:"digests"`
}

type batchPlan struct {
	books       []control.ProbeBook
	resultLimit int
}

func readBatch(path string, name string) (batchPlan, error) {
	workload, err := readWorkload(path)
	if err != nil {
		return batchPlan{}, err
	}
	return workload.batch(name)
}

func readWorkload(path string) (workloadFile, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return workloadFile{}, err
	}
	workload := workloadFile{}
	if err := json.Unmarshal(content, &workload); err != nil {
		return workloadFile{}, fmt.Errorf("read workload %s: %w", path, err)
	}
	return workload, nil
}

func (workload workloadFile) batch(name string) (batchPlan, error) {
	probes := map[models.BookID]control.ProbeBook{}
	for _, probe := range workload.Probes {
		probes[probe.BookID] = control.ProbeBook{BookID: probe.BookID, Word: probe.Word, Postings: probe.Postings}
	}
	for _, batch := range workload.Batches {
		if batch.Name != name {
			continue
		}
		books := make([]control.ProbeBook, 0, len(batch.BookIDs))
		for _, bookID := range batch.BookIDs {
			probe, found := probes[bookID]
			if !found {
				return batchPlan{}, fmt.Errorf("book %d of batch %s has no probe word", bookID, name)
			}
			books = append(books, probe)
		}
		return batchPlan{books: books, resultLimit: workload.ProbeLimit}, nil
	}
	return batchPlan{}, fmt.Errorf("the workload has no batch named %q", name)
}

type consulSearchInstances struct {
	agent consul.Agent
}

func (instances consulSearchInstances) ReadySearchInstances(ctx context.Context) ([]control.SearchInstance, error) {
	passing, err := instances.agent.PassingInstances(ctx, searchServiceName)
	if err != nil {
		return []control.SearchInstance{}, err
	}
	ready := make([]control.SearchInstance, 0, len(passing))
	for _, instance := range passing {
		baseURL := "http://" + net.JoinHostPort(instance.Address, strconv.Itoa(instance.Port))
		ready = append(ready, control.SearchInstance{ID: instance.ID, Node: instance.Node, BaseURL: baseURL})
	}
	return ready, nil
}

func runBatch(ctx context.Context, config controlConfig, board mongodb.TaskQueue) error {
	plan, err := readBatch(config.workloadPath, config.batch)
	if err != nil {
		return err
	}
	probe, err := newBatchProbe(config, board, plan.resultLimit)
	if err != nil {
		return err
	}
	slog.Info("[CONTROL] starting batch", "batch", config.batch, "books", len(plan.books), "probe_interval", probeInterval,
		"queries_per_instance", probeQueriesPerInstance, "result_limit", plan.resultLimit, "hold", config.hold,
		"submit_at", config.submitAt,
		"wait_timeout", config.waitTimeout)
	waitCtx, cancel := context.WithTimeout(ctx, config.waitTimeout)
	defer cancel()
	report, err := probe.Run(waitCtx, config.batch, plan.books)
	logBatchReport(report)
	if err != nil {
		return fmt.Errorf("batch %s stopped before every book was visible or failed: %w", config.batch, err)
	}
	return nil
}

func newBatchProbe(config controlConfig, board mongodb.TaskQueue, resultLimit int) (control.FreshnessProbe, error) {
	agent, err := consul.NewAgent(config.consulURL, os.Getenv(consul.TokenEnvironmentVariable))
	if err != nil {
		return control.FreshnessProbe{}, err
	}
	return control.NewFreshnessProbe(board, consulSearchInstances{agent: agent},
		httpclient.NewInstanceSearchClient(config.requestTimeout),
		control.FreshnessSettings{Interval: probeInterval, QueriesPerInstance: probeQueriesPerInstance, ResultLimit: resultLimit,
			Hold: config.hold, SubmitAt: config.submitTime})
}

func logBatchReport(report control.FreshnessReport) {
	for _, book := range report.Books {
		slog.Info("[CONTROL] book timings", "batch", report.Batch, "book_id", book.BookID, "postings", book.Postings,
			"ingested_at", timestamp(book.IngestedAt), "index_started_at", timestamp(book.IndexStartedAt),
			"indexed_at", timestamp(book.IndexedAt), "visible_on_all_at", timestamp(book.AllVisibleAt),
			"freshness", book.Freshness().Round(time.Millisecond), "failed", book.Failed)
	}
	summary := report.Summary()
	slog.Info("[CONTROL] batch finished", "batch", report.Batch, "books", summary.Books, "ingested", summary.Ingested,
		"indexed", summary.Indexed, "visible_on_all", summary.Visible, "failed", summary.Failed,
		"never_visible", summary.NeverVisible, "started_at", timestamp(report.StartedAt),
		"settled_at", timestamp(report.SettledAt), "finished_at", timestamp(report.FinishedAt),
		"elapsed", report.FinishedAt.Sub(report.StartedAt).Round(time.Millisecond),
		"freshness_median", summary.FreshnessMedian.Round(time.Millisecond),
		"freshness_p95", summary.FreshnessP95.Round(time.Millisecond),
		"freshness_max", summary.FreshnessMax.Round(time.Millisecond),
		"ingest_books_per_second", fmt.Sprintf("%.2f", summary.IngestBooksPerSecond),
		"index_postings_per_second", fmt.Sprintf("%.0f", summary.IndexPostingsPerSecond),
		"instances", report.Nodes, "probe_queries", summary.Queries, "probe_query_errors", summary.QueryErrors)
}

func timestamp(moment time.Time) string {
	if moment.IsZero() {
		return ""
	}
	return moment.Format(time.RFC3339Nano)
}
