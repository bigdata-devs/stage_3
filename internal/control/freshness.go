package control

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"boogle-engine/internal/logctx"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// ErrBatchAlreadyListed marks a batch with a book already on the task list: its timings would not
// start at the submission of the batch.
var ErrBatchAlreadyListed = errors.New("a book of the batch is already on the task list")

// ProbeBook is one book of an update batch, the word whose search shows whether an instance sees
// it, and the postings it adds to the index (DECISIONS.md #28).
type ProbeBook struct {
	BookID   models.BookID
	Word     string
	Postings int
}

// FreshnessSettings tunes the probe: the time between two rounds, the most probe queries sent to
// one instance in a round, the result limit of each probe query, the shortest time it keeps
// watching from the submission even once every book is settled (so a fault run records every
// change of the ready instances), the moment to submit the batch (zero: at once) and the clock of
// every timing. With a submission moment, the process can start early and still submit on time,
// whatever it takes to start (a fault run submits just before the kill, DECISIONS.md #28).
type FreshnessSettings struct {
	Interval           time.Duration
	QueriesPerInstance int
	ResultLimit        int
	Hold               time.Duration
	SubmitAt           time.Time
	Now                func() time.Time
}

// FreshnessProbe submits an update batch to the shared task list and measures, on its own clock,
// when each book is ingested, when it is indexed and when every ready search instance returns it.
type FreshnessProbe struct {
	board     TaskBoard
	instances ReadyInstanceLister
	searcher  InstanceSearcher
	settings  FreshnessSettings
}

func NewFreshnessProbe(board TaskBoard, instances ReadyInstanceLister, searcher InstanceSearcher,
	settings FreshnessSettings) (FreshnessProbe, error) {
	if board == nil || instances == nil || searcher == nil {
		return FreshnessProbe{}, ErrMissingDependency
	}
	if settings.Interval <= 0 || settings.QueriesPerInstance < 1 || settings.ResultLimit < 1 || settings.Hold < 0 {
		return FreshnessProbe{}, fmt.Errorf("invalid freshness settings: interval %s, %d queries per instance, limit %d, hold %s",
			settings.Interval, settings.QueriesPerInstance, settings.ResultLimit, settings.Hold)
	}
	if settings.Now == nil {
		settings.Now = time.Now
	}
	return FreshnessProbe{board: board, instances: instances, searcher: searcher, settings: settings}, nil
}

// Run submits the ingest tasks of books, at the submission moment of its settings if it has one,
// and probes until every book is failed or returned by every ready instance, and at least for the
// hold of its settings. When ctx ends first it returns what it saw together with ctx's error.
func (probe FreshnessProbe) Run(ctx context.Context, batch string, books []ProbeBook) (FreshnessReport, error) {
	ctx = logctx.With(ctx, "batch", batch)
	bookIDs, err := probeBookIDs(books)
	if err != nil {
		return FreshnessReport{}, err
	}
	if err := probe.checkUnlisted(ctx, bookIDs); err != nil {
		return FreshnessReport{}, err
	}
	if err := probe.waitToSubmit(ctx); err != nil {
		return FreshnessReport{}, err
	}
	report := newFreshnessReport(batch, books, probe.settings.Now())
	if _, err := probe.board.Submit(ctx, tasks.KindIngest, bookIDs); err != nil {
		return report, err
	}
	slog.InfoContext(ctx, "[CONTROL] batch submitted", "books", len(books))
	run := &probeRun{probe: probe, report: &report, bookIDs: bookIDs, burst: map[string]bool{}}
	err = run.watch(ctx)
	report.FinishedAt = probe.settings.Now()
	return report, err
}

func (probe FreshnessProbe) waitToSubmit(ctx context.Context) error {
	if probe.settings.SubmitAt.IsZero() {
		return nil
	}
	submitAt := probe.settings.SubmitAt.UTC().Format(time.RFC3339Nano)
	left := probe.settings.SubmitAt.Sub(probe.settings.Now())
	if left <= 0 {
		slog.WarnContext(ctx, "[CONTROL] submission moment already passed", "submit_at", submitAt,
			"late", (-left).Round(time.Millisecond))
		return nil
	}
	slog.InfoContext(ctx, "[CONTROL] waiting to submit", "submit_at", submitAt, "left", left.Round(time.Millisecond))
	return pause(ctx, left)
}

func probeBookIDs(books []ProbeBook) ([]models.BookID, error) {
	bookIDs := make([]models.BookID, 0, len(books))
	for _, book := range books {
		if book.Word == "" || slices.Contains(bookIDs, book.BookID) {
			return []models.BookID{}, fmt.Errorf("book %d of the batch has no probe word or is repeated", book.BookID)
		}
		bookIDs = append(bookIDs, book.BookID)
	}
	if len(bookIDs) == 0 {
		return []models.BookID{}, errors.New("the batch holds no book")
	}
	return bookIDs, nil
}

func (probe FreshnessProbe) checkUnlisted(ctx context.Context, bookIDs []models.BookID) error {
	pipelines, err := probe.board.Pipelines(ctx, bookIDs)
	if err != nil {
		return fmt.Errorf("read the task list: %w", err)
	}
	for _, bookID := range bookIDs {
		if pipelines[bookID].Ingest.State != "" {
			return fmt.Errorf("%w: book %d is %s", ErrBatchAlreadyListed, bookID, pipelines[bookID].Outcome())
		}
	}
	return nil
}

type probeRun struct {
	probe   FreshnessProbe
	report  *FreshnessReport
	bookIDs []models.BookID
	ready   []SearchInstance
	burst   map[string]bool
}

func (run *probeRun) watch(ctx context.Context) error {
	for {
		startedAt := run.probe.settings.Now()
		run.round(ctx)
		if run.report.settled() {
			run.report.markSettled(startedAt)
		}
		if run.report.heldFor(run.probe.settings.Hold, startedAt) {
			return nil
		}
		if err := pause(ctx, run.probe.settings.Interval-run.probe.settings.Now().Sub(startedAt)); err != nil {
			return err
		}
	}
}

func (run *probeRun) round(ctx context.Context) {
	run.readPipelines(ctx)
	run.refreshInstances(ctx)
	run.record(ctx, run.queryInstances(ctx))
	run.markVisibleOnAll(ctx)
}

func (run *probeRun) readPipelines(ctx context.Context) {
	pipelines, err := run.probe.board.Pipelines(ctx, run.bookIDs)
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "[CONTROL] could not read the task list, will try again", "error", err)
		}
		return
	}
	observedAt := run.probe.settings.Now()
	for position := range run.report.Books {
		book := &run.report.Books[position]
		if book.observe(pipelines[book.BookID], observedAt) {
			slog.InfoContext(ctx, "[CONTROL] book indexed", "book_id", book.BookID, "postings", book.Postings,
				"indexed_at", book.IndexedAt.Format(time.RFC3339Nano))
		}
	}
}

func (run *probeRun) refreshInstances(ctx context.Context) {
	instances, err := run.probe.instances.ReadySearchInstances(ctx)
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "[CONTROL] could not list the ready search instances, keeping the last list", "error", err)
		}
		return
	}
	if !slices.Equal(instances, run.ready) {
		slog.InfoContext(ctx, "[CONTROL] ready search instances", "instances", instanceIDs(instances))
	}
	run.ready = instances
	for _, instance := range instances {
		run.report.Nodes[instance.ID] = instance.Node
	}
}

func instanceIDs(instances []SearchInstance) []string {
	ids := make([]string, 0, len(instances))
	for _, instance := range instances {
		ids = append(ids, instance.ID)
	}
	return ids
}

type instanceAnswer struct {
	instance SearchInstance
	seen     []sighting
	queries  int
	err      error
}

type sighting struct {
	position int
	at       time.Time
}

func (run *probeRun) queryInstances(ctx context.Context) []instanceAnswer {
	answers := make([]instanceAnswer, len(run.ready))
	var group sync.WaitGroup
	for position, instance := range run.ready {
		pending := run.pendingOn(instance)
		group.Add(1)
		go func() {
			defer group.Done()
			answers[position] = run.probeInstance(ctx, instance, pending)
		}()
	}
	group.Wait()
	return answers
}

func (run *probeRun) pendingOn(instance SearchInstance) []int {
	pending := []int{}
	for position, book := range run.report.Books {
		if book.isIndexed() && book.VisibleAt[instance.ID].IsZero() {
			pending = append(pending, position)
		}
	}
	slices.SortStableFunc(pending, func(left, right int) int {
		return run.report.Books[left].IndexedAt.Compare(run.report.Books[right].IndexedAt)
	})
	if len(pending) > run.probe.settings.QueriesPerInstance && !run.burst[instance.ID] {
		return pending[:run.probe.settings.QueriesPerInstance]
	}
	return pending
}

func (run *probeRun) probeInstance(ctx context.Context, instance SearchInstance, pending []int) instanceAnswer {
	answer := instanceAnswer{instance: instance, seen: []sighting{}}
	for _, position := range pending {
		book := run.report.Books[position]
		sentAt := run.probe.settings.Now()
		page, err := run.probe.searcher.SearchInstance(ctx, instance.BaseURL, book.Word, run.probe.settings.ResultLimit)
		answer.queries++
		if err != nil {
			answer.err = err
			return answer
		}
		if slices.Contains(page.BookIDs, book.BookID) {
			answer.seen = append(answer.seen, sighting{position: position, at: sentAt})
		}
	}
	return answer
}

func (run *probeRun) record(ctx context.Context, answers []instanceAnswer) {
	for _, answer := range answers {
		run.report.Queries += answer.queries
		if answer.err != nil {
			run.report.QueryErrors++
			if ctx.Err() == nil {
				slog.WarnContext(ctx, "[CONTROL] probe query failed", "instance", answer.instance.ID,
					"node", answer.instance.Node, "error", answer.err)
			}
		}
		run.burst[answer.instance.ID] = len(answer.seen) > 0
		for _, seen := range answer.seen {
			book := &run.report.Books[seen.position]
			book.VisibleAt[answer.instance.ID] = seen.at
			slog.InfoContext(ctx, "[CONTROL] book visible", "book_id", book.BookID, "instance", answer.instance.ID,
				"node", answer.instance.Node, "visible_at", seen.at.Format(time.RFC3339Nano),
				"freshness", seen.at.Sub(book.IndexedAt).Round(time.Millisecond))
		}
	}
}

func (run *probeRun) markVisibleOnAll(ctx context.Context) {
	for position := range run.report.Books {
		book := &run.report.Books[position]
		if !book.isIndexed() || !book.AllVisibleAt.IsZero() {
			continue
		}
		if latest, visible := book.latestSighting(run.ready); visible {
			book.AllVisibleAt = latest
			slog.InfoContext(ctx, "[CONTROL] book visible on every ready instance", "book_id", book.BookID,
				"instances", len(run.ready), "freshness", book.Freshness().Round(time.Millisecond))
		}
	}
}
