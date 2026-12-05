package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"boogle-engine/internal/consul"
	"boogle-engine/internal/control"
	"boogle-engine/internal/control/httpclient"
	"boogle-engine/internal/models"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/objectstore"
)

const reconcileWorkers = 8

func (workload workloadFile) expectations() control.ReconcileExpectations {
	expected := control.ReconcileExpectations{Digests: map[models.BookID]models.BookDigest{},
		Probes: map[models.BookID]control.ProbeBook{}}
	for _, digest := range workload.Digests {
		expected.Digests[digest.BookID] = digest.BookDigest
	}
	for _, probe := range workload.Probes {
		expected.Probes[probe.BookID] = control.ProbeBook{BookID: probe.BookID, Word: probe.Word, Postings: probe.Postings}
	}
	return expected
}

func runReconcile(ctx context.Context, config controlConfig, client mongodb.Client, board mongodb.TaskQueue) error {
	workload, err := readWorkload(config.workloadPath)
	if err != nil {
		return err
	}
	reconciler, err := newReconciler(config, client, board, workload.ProbeLimit)
	if err != nil {
		return err
	}
	slog.Info("[CONTROL] reconciling", "object_store", config.objectStoreURL, "search_url", config.searchURL,
		"expected_digests", len(workload.Digests), "probed_books", len(workload.Probes))
	startedAt := time.Now()
	report, err := reconciler.Reconcile(ctx, workload.expectations())
	if err != nil && !errors.Is(err, control.ErrIntegrityBreach) {
		return err
	}
	logReconcileReport(report, time.Since(startedAt))
	return err
}

func newReconciler(config controlConfig, client mongodb.Client, board mongodb.TaskQueue, resultLimit int) (control.Reconciler, error) {
	store, err := objectstore.New(objectstore.ConfigFromEnvironment(config.objectStoreURL))
	if err != nil {
		return control.Reconciler{}, fmt.Errorf("configure object store: %w", err)
	}
	agent, err := consul.NewAgent(config.consulURL, os.Getenv(consul.TokenEnvironmentVariable))
	if err != nil {
		return control.Reconciler{}, err
	}
	return control.NewReconciler(control.ReconcilePorts{Ledger: board, Store: store,
		Search: httpclient.NewSearchClient(config.searchURL, config.requestTimeout), Instances: consulSearchInstances{agent: agent},
		Searcher: httpclient.NewInstanceSearchClient(config.requestTimeout), Postings: mongodb.NewBookPostingCounter(client),
		Snapshots: mongodb.NewSnapshotPointer(client)},
		control.ReconcileSettings{Workers: reconcileWorkers, ResultLimit: resultLimit})
}

func logReconcileReport(report control.ReconcileReport, elapsed time.Duration) {
	for _, check := range report.Books {
		if check.Class == control.ClassIntact {
			continue
		}
		slog.Info("[CONTROL] book not intact", "book_id", check.BookID, "class", check.Class,
			"details", strings.Join(check.Details, "; "), "ingest", taskSummary(check.Ingest), "index", taskSummary(check.Index))
	}
	for _, record := range report.Retried {
		slog.Info("[CONTROL] task retried", "kind", record.Kind, "book_id", record.BookID, "attempts", record.Attempts,
			"state", record.State, "owner", record.Owner, "claimed_at", timestamp(record.ClaimedAt),
			"completed_at", timestamp(record.CompletedAt), "last_error", record.LastError)
	}
	attributes := []any{"books", len(report.Books)}
	for _, class := range control.IntegrityClasses {
		attributes = append(attributes, class, report.Counts[class])
	}
	attributes = append(attributes, "retried_tasks", len(report.Retried), "stored_books", report.StoredBooks,
		"unlisted", report.Unlisted, "unchecked_digests", report.UncheckedDigests, "instances", instanceIDs(report.Instances),
		"index_versions", report.IndexVersions, "published_snapshot", report.PublishedSnapshot, "elapsed", elapsed.Round(time.Millisecond))
	slog.Info("[CONTROL] reconcile finished", attributes...)
}

func instanceIDs(instances []control.SearchInstance) []string {
	ids := make([]string, 0, len(instances))
	for _, instance := range instances {
		ids = append(ids, instance.ID)
	}
	return ids
}

func taskSummary(record control.TaskRecord) string {
	if record.State == "" {
		return "none"
	}
	return fmt.Sprintf("%s by %s after %d attempt(s)", record.State, record.Owner, record.Attempts)
}
