package control

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// Integrity classes of a book (DECISIONS.md #28), from the most to the least severe; a book takes
// the most severe class any of its checks found.
const (
	ClassLost         = "lost"
	ClassCorrupt      = "corrupt"
	ClassUnpublished  = "unpublished"
	ClassNotVisible   = "not_visible"
	ClassInaccessible = "inaccessible"
	ClassFailed       = "failed"
	ClassInProgress   = "in_progress"
	ClassIntact       = "intact"
)

// IntegrityClasses lists the classes from the most to the least severe.
var IntegrityClasses = []string{ClassLost, ClassCorrupt, ClassUnpublished, ClassNotVisible, ClassInaccessible,
	ClassFailed, ClassInProgress, ClassIntact}

// ErrIntegrityBreach marks a reconciliation that found acknowledged work lost, corrupt,
// unpublished or not visible.
var ErrIntegrityBreach = errors.New("acknowledged work is lost, corrupt, unpublished or not visible")

// ReconcileExpectations is what the corpus says the cluster must hold: the digest of every book
// and the probe word of the books of the update batches.
type ReconcileExpectations struct {
	Digests map[models.BookID]models.BookDigest
	Probes  map[models.BookID]ProbeBook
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
// instances and the index versions each of them answered with (Design A snapshots; none in a
// design that does not name one).
type ReconcileReport struct {
	Books            []BookCheck
	Counts           map[string]int
	Retried          []TaskRecord
	StoredBooks      int
	Unlisted         []models.BookID
	UncheckedDigests []models.BookID
	Instances        []SearchInstance
	IndexVersions    map[string][]string
}

// Breached reports whether any acknowledged work is lost, corrupt, unpublished or not visible.
func (report ReconcileReport) Breached() bool {
	return report.Counts[ClassLost]+report.Counts[ClassCorrupt]+report.Counts[ClassUnpublished]+
		report.Counts[ClassNotVisible] > 0
}

// Reconciler checks, book by book, that the work the task list acknowledges survived (statement
// §5.3): every book whose ingestion is done is in the object store, intact and equal to the
// corpus; every book whose indexing is done is published, and every ready search instance returns
// it for its probe word. A check that cannot reach the store or search makes the book
// inaccessible rather than lost.
type Reconciler struct {
	ledger    TaskLedger
	store     StoredBookReader
	search    SearchService
	instances ReadyInstanceLister
	searcher  InstanceSearcher
	settings  ReconcileSettings
}

func NewReconciler(ledger TaskLedger, store StoredBookReader, search SearchService, instances ReadyInstanceLister,
	searcher InstanceSearcher, settings ReconcileSettings) (Reconciler, error) {
	if ledger == nil || store == nil || search == nil || instances == nil || searcher == nil {
		return Reconciler{}, ErrMissingDependency
	}
	if settings.Workers < 1 || settings.ResultLimit < 1 {
		return Reconciler{}, fmt.Errorf("invalid reconcile settings: %d workers, limit %d", settings.Workers, settings.ResultLimit)
	}
	return Reconciler{ledger: ledger, store: store, search: search, instances: instances, searcher: searcher,
		settings: settings}, nil
}

// Reconcile checks every book of the task list. It returns ErrIntegrityBreach with the report when
// acknowledged work is lost, corrupt, unpublished or not visible, and an error alone when the task
// list cannot be read. A store listing or instance list that fails is reported in the report's
// checks rather than stopping the reconciliation.
func (reconciler Reconciler) Reconcile(ctx context.Context, expected ReconcileExpectations) (ReconcileReport, error) {
	records, err := reconciler.ledger.BookTasks(ctx)
	if err != nil {
		return ReconcileReport{}, fmt.Errorf("read the task list: %w", err)
	}
	books := tasksByBook(records)
	run := reconcileRun{reconciler: reconciler, expected: expected}
	run.listInstances(ctx)
	report := ReconcileReport{Books: run.checkAll(ctx, books), Retried: retried(records), Instances: run.instances}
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
}

func (run *reconcileRun) listInstances(ctx context.Context) {
	instances, err := run.reconciler.instances.ReadySearchInstances(ctx)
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
	book, err := run.reconciler.store.ReadBook(ctx, check.BookID)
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
	published, err := run.reconciler.search.IsPublished(ctx, check.BookID)
	switch {
	case err != nil:
		check.raise(ClassInaccessible, "search: "+err.Error())
	case !published:
		check.raise(ClassUnpublished, "indexing acknowledged, but search does not publish it")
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
		answer, err := run.reconciler.searcher.SearchInstance(ctx, instance.BaseURL, probe.Word, run.reconciler.settings.ResultLimit)
		if err != nil {
			check.raise(ClassInaccessible, fmt.Sprintf("instance %s: %v", instance.ID, err))
			continue
		}
		if answer.IndexVersion != "" {
			check.versions[instance.ID] = answer.IndexVersion
		}
		if !slices.Contains(answer.BookIDs, check.BookID) {
			check.raise(ClassNotVisible, fmt.Sprintf("instance %s on %s does not return it for %q", instance.ID, instance.Node, probe.Word))
		}
	}
}

func (run *reconcileRun) addStoredBooks(ctx context.Context, report *ReconcileReport, books []bookTasks) {
	report.Unlisted = []models.BookID{}
	stored, err := run.reconciler.store.ListBookIDs(ctx)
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
