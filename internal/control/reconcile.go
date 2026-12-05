package control

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"

	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// Integrity classes of a book (DECISIONS.md #28), from the most to the least severe; a book takes
// the most severe class any of its checks found.
const (
	ClassLost         = "lost"
	ClassCorrupt      = "corrupt"
	ClassDuplicated   = "duplicated"
	ClassUnpublished  = "unpublished"
	ClassNotVisible   = "not_visible"
	ClassInaccessible = "inaccessible"
	ClassStale        = "stale"
	ClassFailed       = "failed"
	ClassInProgress   = "in_progress"
	ClassIntact       = "intact"
)

// IntegrityClasses lists the classes from the most to the least severe.
var IntegrityClasses = []string{ClassLost, ClassCorrupt, ClassDuplicated, ClassUnpublished, ClassNotVisible,
	ClassInaccessible, ClassStale, ClassFailed, ClassInProgress, ClassIntact}

// ErrIntegrityBreach marks a reconciliation that found acknowledged work lost, corrupt,
// duplicated, unpublished or not visible.
var ErrIntegrityBreach = errors.New("acknowledged work is lost, corrupt, duplicated, unpublished or not visible")

// ReconcileExpectations is what the corpus says the cluster must hold: the digest of every book
// and the probe word and posting count of the books of the update batches.
type ReconcileExpectations struct {
	Digests map[models.BookID]models.BookDigest
	Probes  map[models.BookID]ProbeBook
}

// ReconcilePorts are what the reconciliation reads: the task list, the object store, the search
// API, the ready search instances and each one's own answers, the postings the datamart holds per
// book and the Design A snapshot pointer (a zero Published in a design without snapshots).
type ReconcilePorts struct {
	Ledger    TaskLedger
	Store     StoredBookReader
	Search    SearchService
	Instances ReadyInstanceLister
	Searcher  InstanceSearcher
	Postings  PostingCounter
	Snapshots SnapshotReader
}

// ReconcileSettings tunes the reconciliation: how many books are checked at once and the result
// limit of each probe query.
type ReconcileSettings struct {
	Workers     int
	ResultLimit int
}

// BookCheck is the verdict on one book of the task list: its class, the reasons behind it and its
// two tasks.
type BookCheck struct {
	BookID   models.BookID
	Class    string
	Details  []string
	Ingest   TaskRecord
	Index    TaskRecord
	versions map[string]string
}

func (check *BookCheck) raise(class string, detail string) {
	check.Details = append(check.Details, detail)
	if slices.Index(IntegrityClasses, class) < slices.Index(IntegrityClasses, check.Class) {
		check.Class = class
	}
}

// ReconcileReport is the outcome of one reconciliation: a check per book of the task list in ID
// order, how many books fell in each class, the tasks that needed more than one attempt, the
// stored books missing from the task list, the books with no expected digest, the ready search
// instances, the index versions each of them answered with and the snapshot published when the
// reconciliation started (Design A; none and 0 in a design without snapshots).
type ReconcileReport struct {
	Books             []BookCheck
	Counts            map[string]int
	Retried           []TaskRecord
	StoredBooks       int
	Unlisted          []models.BookID
	UncheckedDigests  []models.BookID
	Instances         []SearchInstance
	IndexVersions     map[string][]string
	PublishedSnapshot int
}

// Breached reports whether any acknowledged work is lost, corrupt, duplicated, unpublished or not
// visible.
func (report ReconcileReport) Breached() bool {
	return report.Counts[ClassLost]+report.Counts[ClassCorrupt]+report.Counts[ClassDuplicated]+
		report.Counts[ClassUnpublished]+report.Counts[ClassNotVisible] > 0
}

// Reconciler checks, book by book, that the work the task list acknowledges survived (statement
// §5.3): every book whose ingestion is done is in the object store, intact and equal to the
// corpus; every book whose indexing is done is published, and every ready search instance returns
// it once for its probe word; a probed book holds in the datamart exactly the postings the corpus
// gives it, no fewer (corrupt) and no more (duplicated). A check that cannot reach a service makes
// the book inaccessible rather than lost. In Design A a book search does not show yet is stale,
// not unpublished or not visible, when it was indexed after the published snapshot was exported or
// the instance answered with an older snapshot: it is waiting for publication, not lost.
type Reconciler struct {
	ports    ReconcilePorts
	settings ReconcileSettings
}

func NewReconciler(ports ReconcilePorts, settings ReconcileSettings) (Reconciler, error) {
	if ports.Ledger == nil || ports.Store == nil || ports.Search == nil || ports.Instances == nil || ports.Searcher == nil ||
		ports.Postings == nil || ports.Snapshots == nil {
		return Reconciler{}, ErrMissingDependency
	}
	if settings.Workers < 1 || settings.ResultLimit < 1 {
		return Reconciler{}, fmt.Errorf("invalid reconcile settings: %d workers, limit %d", settings.Workers, settings.ResultLimit)
	}
	return Reconciler{ports: ports, settings: settings}, nil
}

// Reconcile checks every book of the task list. It returns ErrIntegrityBreach with the report when
// acknowledged work is lost, corrupt, duplicated, unpublished or not visible, and an error alone
// when the task list cannot be read. A store listing, instance list or snapshot pointer that fails
// is reported in the report's checks rather than stopping the reconciliation.
func (reconciler Reconciler) Reconcile(ctx context.Context, expected ReconcileExpectations) (ReconcileReport, error) {
	records, err := reconciler.ports.Ledger.BookTasks(ctx)
	if err != nil {
		return ReconcileReport{}, fmt.Errorf("read the task list: %w", err)
	}
	books := tasksByBook(records)
	run := reconcileRun{reconciler: reconciler, expected: expected}
	run.readPublished(ctx)
	run.listInstances(ctx)
	report := ReconcileReport{Books: run.checkAll(ctx, books), Retried: retried(records), Instances: run.instances,
		PublishedSnapshot: run.published.Sequence}
	run.addStoredBooks(ctx, &report, books)
	report.summarize(expected)
	if report.Breached() {
		return report, ErrIntegrityBreach
	}
	return report, nil
}

type bookTasks struct {
	bookID models.BookID
	ingest TaskRecord
	index  TaskRecord
}

func tasksByBook(records []TaskRecord) []bookTasks {
	byBook := map[models.BookID]*bookTasks{}
	for _, record := range records {
		book, found := byBook[record.BookID]
		if !found {
			book = &bookTasks{bookID: record.BookID}
			byBook[record.BookID] = book
		}
		switch record.Kind {
		case tasks.KindIngest:
			book.ingest = record
		case tasks.KindIndex:
			book.index = record
		}
	}
	books := make([]bookTasks, 0, len(byBook))
	for _, book := range byBook {
		books = append(books, *book)
	}
	slices.SortFunc(books, func(left, right bookTasks) int { return int(left.bookID) - int(right.bookID) })
	return books
}

func retried(records []TaskRecord) []TaskRecord {
	several := []TaskRecord{}
	for _, record := range records {
		if record.Attempts > 1 {
			several = append(several, record)
		}
	}
	slices.SortFunc(several, func(left, right TaskRecord) int { return int(left.BookID) - int(right.BookID) })
	return several
}

type reconcileRun struct {
	reconciler   Reconciler
	expected     ReconcileExpectations
	instances    []SearchInstance
	instancesErr error
	published    indexpublisher.Published
	publishedErr error
}

func (run *reconcileRun) readPublished(ctx context.Context) {
	run.published, run.publishedErr = run.reconciler.ports.Snapshots.PublishedSnapshot(ctx)
	if run.publishedErr != nil {
		run.published = indexpublisher.Published{}
	}
}

func (run *reconcileRun) listInstances(ctx context.Context) {
	instances, err := run.reconciler.ports.Instances.ReadySearchInstances(ctx)
	run.instances, run.instancesErr = instances, err
	if err != nil {
		run.instances = []SearchInstance{}
	}
}

func (run *reconcileRun) checkAll(ctx context.Context, books []bookTasks) []BookCheck {
	checks := make([]BookCheck, len(books))
	positions := make(chan int)
	var group sync.WaitGroup
	for range run.reconciler.settings.Workers {
		group.Add(1)
		go func() {
			defer group.Done()
			for position := range positions {
				checks[position] = run.check(ctx, books[position])
			}
		}()
	}
	for position := range books {
		positions <- position
	}
	close(positions)
	group.Wait()
	return checks
}

func (run *reconcileRun) check(ctx context.Context, book bookTasks) BookCheck {
	check := BookCheck{BookID: book.bookID, Class: ClassIntact, Details: []string{}, Ingest: book.ingest, Index: book.index,
		versions: map[string]string{}}
	if book.ingest.State == tasks.StateDone {
		run.checkStored(ctx, &check)
	}
	if book.index.State == tasks.StateDone {
		run.checkPublished(ctx, &check)
		run.checkPostings(ctx, &check)
		run.checkVisible(ctx, &check)
		return check
	}
	if book.ingest.State == tasks.StateFailed || book.index.State == tasks.StateFailed {
		check.raise(ClassFailed, fmt.Sprintf("task failed: %s%s", book.ingest.LastError, book.index.LastError))
		return check
	}
	check.raise(ClassInProgress, fmt.Sprintf("not acknowledged: ingest %q, index %q", book.ingest.State, book.index.State))
	return check
}

func (run *reconcileRun) checkStored(ctx context.Context, check *BookCheck) {
	book, err := run.reconciler.ports.Store.ReadBook(ctx, check.BookID)
	switch {
	case errors.Is(err, models.ErrBookNotFound):
		check.raise(ClassLost, "ingestion acknowledged, but the object store does not hold it")
	case errors.Is(err, models.ErrBookCorrupt):
		check.raise(ClassCorrupt, "object store: "+err.Error())
	case err != nil:
		check.raise(ClassInaccessible, "object store: "+err.Error())
	default:
		run.compareDigest(check, models.DigestOf(book))
	}
}

func (run *reconcileRun) compareDigest(check *BookCheck, stored models.BookDigest) {
	expected, known := run.expected.Digests[check.BookID]
	if !known {
		return
	}
	if stored.Header != expected.Header {
		check.raise(ClassCorrupt, "stored header differs from the corpus")
	}
	if stored.Body != expected.Body {
		check.raise(ClassCorrupt, "stored body differs from the corpus")
	}
}

func (run *reconcileRun) checkPublished(ctx context.Context, check *BookCheck) {
	published, err := run.reconciler.ports.Search.IsPublished(ctx, check.BookID)
	switch {
	case err != nil:
		check.raise(ClassInaccessible, "search: "+err.Error())
	case !published:
		run.raiseMissing(check, ClassUnpublished, "indexing acknowledged, but search does not publish it", "")
	}
}

func (run *reconcileRun) checkPostings(ctx context.Context, check *BookCheck) {
	probe, probed := run.expected.Probes[check.BookID]
	if !probed || probe.Postings < 1 {
		return
	}
	stored, err := run.reconciler.ports.Postings.CountBookPostings(ctx, check.BookID)
	switch {
	case err != nil:
		check.raise(ClassInaccessible, "datamart: "+err.Error())
	case stored > probe.Postings:
		check.raise(ClassDuplicated, fmt.Sprintf("the datamart holds %d postings of it, the corpus gives %d", stored, probe.Postings))
	case stored < probe.Postings:
		check.raise(ClassCorrupt, fmt.Sprintf("index incomplete: the datamart holds %d postings of it, the corpus gives %d",
			stored, probe.Postings))
	}
}

func (run *reconcileRun) checkVisible(ctx context.Context, check *BookCheck) {
	probe, probed := run.expected.Probes[check.BookID]
	if !probed {
		return
	}
	if run.instancesErr != nil {
		check.raise(ClassInaccessible, "consul: "+run.instancesErr.Error())
		return
	}
	for _, instance := range run.instances {
		answer, err := run.reconciler.ports.Searcher.SearchInstance(ctx, instance.BaseURL, probe.Word, run.reconciler.settings.ResultLimit)
		if err != nil {
			check.raise(ClassInaccessible, fmt.Sprintf("instance %s: %v", instance.ID, err))
			continue
		}
		if answer.IndexVersion != "" {
			check.versions[instance.ID] = answer.IndexVersion
		}
		run.compareAnswer(check, instance, probe.Word, answer)
	}
}

func (run *reconcileRun) compareAnswer(check *BookCheck, instance SearchInstance, word string, answer QueryAnswer) {
	copies := 0
	for _, bookID := range answer.BookIDs {
		if bookID == check.BookID {
			copies++
		}
	}
	switch {
	case copies > 1:
		check.raise(ClassDuplicated, fmt.Sprintf("instance %s on %s returns it %d times for %q", instance.ID, instance.Node, copies, word))
	case copies == 0:
		run.raiseMissing(check, ClassNotVisible,
			fmt.Sprintf("instance %s on %s does not return it for %q", instance.ID, instance.Node, word), answer.IndexVersion)
	}
}

// raiseMissing classes a book search does not show: stale when it only waits for a newer Design A
// snapshot, inaccessible when the snapshot pointer could not be read to tell, class otherwise.
func (run *reconcileRun) raiseMissing(check *BookCheck, class string, detail string, answeredVersion string) {
	if run.publishedErr != nil {
		check.raise(ClassInaccessible, detail+"; snapshot pointer unreadable: "+run.publishedErr.Error())
		return
	}
	if reason := run.lagBehind(check, answeredVersion); reason != "" {
		check.raise(ClassStale, detail+": "+reason)
		return
	}
	check.raise(class, detail)
}

func (run *reconcileRun) lagBehind(check *BookCheck, answeredVersion string) string {
	published := run.published
	if published.Sequence == 0 {
		return ""
	}
	if !published.ExportedFrom.IsZero() && !check.Index.CompletedAt.Before(published.ExportedFrom) {
		return fmt.Sprintf("indexed after the export of snapshot %d began", published.Sequence)
	}
	if answered, err := strconv.Atoi(answeredVersion); err == nil && answered < published.Sequence {
		return fmt.Sprintf("answered with snapshot %d while %d is published", answered, published.Sequence)
	}
	return ""
}

func (run *reconcileRun) addStoredBooks(ctx context.Context, report *ReconcileReport, books []bookTasks) {
	report.Unlisted = []models.BookID{}
	stored, err := run.reconciler.ports.Store.ListBookIDs(ctx)
	if err != nil {
		report.StoredBooks = -1
		return
	}
	report.StoredBooks = len(stored)
	listed := map[models.BookID]bool{}
	for _, book := range books {
		listed[book.bookID] = true
	}
	for _, bookID := range stored {
		if !listed[bookID] {
			report.Unlisted = append(report.Unlisted, bookID)
		}
	}
	slices.Sort(report.Unlisted)
}

func (report *ReconcileReport) summarize(expected ReconcileExpectations) {
	report.Counts = map[string]int{}
	report.UncheckedDigests = []models.BookID{}
	report.IndexVersions = map[string][]string{}
	for _, check := range report.Books {
		report.Counts[check.Class]++
		if _, known := expected.Digests[check.BookID]; !known && check.Ingest.State == tasks.StateDone {
			report.UncheckedDigests = append(report.UncheckedDigests, check.BookID)
		}
		for instance, version := range check.versions {
			if !slices.Contains(report.IndexVersions[instance], version) {
				report.IndexVersions[instance] = append(report.IndexVersions[instance], version)
			}
		}
	}
	for instance := range report.IndexVersions {
		slices.Sort(report.IndexVersions[instance])
	}
}
