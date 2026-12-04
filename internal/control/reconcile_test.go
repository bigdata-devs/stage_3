package control

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

type fakeLedger struct {
	records []TaskRecord
	err     error
}

func (ledger fakeLedger) BookTasks(context.Context) ([]TaskRecord, error) {
	return slices.Clone(ledger.records), ledger.err
}

type fakeStore struct {
	books  map[models.BookID]models.Book
	errors map[models.BookID]error
}

func (store fakeStore) ListBookIDs(context.Context) ([]models.BookID, error) {
	bookIDs := []models.BookID{}
	for bookID := range store.books {
		bookIDs = append(bookIDs, bookID)
	}
	return bookIDs, nil
}

func (store fakeStore) ReadBook(_ context.Context, bookID models.BookID) (models.Book, error) {
	if err := store.errors[bookID]; err != nil {
		return models.Book{}, err
	}
	book, found := store.books[bookID]
	if !found {
		return models.Book{}, models.ErrBookNotFound
	}
	return book, nil
}

type fakePublication struct {
	mutex       sync.Mutex
	unpublished map[models.BookID]bool
}

func (publication *fakePublication) IsPublished(_ context.Context, bookID models.BookID) (bool, error) {
	publication.mutex.Lock()
	defer publication.mutex.Unlock()
	return !publication.unpublished[bookID], nil
}

type instanceListFunc func(context.Context) ([]SearchInstance, error)

func (list instanceListFunc) ReadySearchInstances(ctx context.Context) ([]SearchInstance, error) {
	return list(ctx)
}

func readyInstances(instances ...SearchInstance) instanceListFunc {
	return func(context.Context) ([]SearchInstance, error) { return instances, nil }
}

func bookOf(bookID models.BookID) models.Book {
	return models.Book{ID: bookID, Header: fmt.Sprintf("Title: book %d", bookID), Body: fmt.Sprintf("body of book %d", bookID)}
}

func acknowledged(bookID models.BookID, indexAttempts int) []TaskRecord {
	return []TaskRecord{
		{Kind: tasks.KindIngest, BookID: bookID, State: tasks.StateDone, Owner: "pc-1416", Attempts: 1},
		{Kind: tasks.KindIndex, BookID: bookID, State: tasks.StateDone, Owner: "pc-1415", Attempts: indexAttempts},
	}
}

type reconcileFixture struct {
	records     []TaskRecord
	store       fakeStore
	publication *fakePublication
	searcher    *fakeSearcher
	expected    ReconcileExpectations
}

func newReconcileFixture() *reconcileFixture {
	return &reconcileFixture{
		store:       fakeStore{books: map[models.BookID]models.Book{}, errors: map[models.BookID]error{}},
		publication: &fakePublication{unpublished: map[models.BookID]bool{}},
		searcher:    newFakeSearcher(),
		expected:    ReconcileExpectations{Digests: map[models.BookID]models.BookDigest{}, Probes: map[models.BookID]ProbeBook{}},
	}
}

func (fixture *reconcileFixture) addIntact(bookID models.BookID, indexAttempts int) {
	fixture.records = append(fixture.records, acknowledged(bookID, indexAttempts)...)
	fixture.store.books[bookID] = bookOf(bookID)
	fixture.expected.Digests[bookID] = models.DigestOf(bookOf(bookID))
}

func (fixture *reconcileFixture) addProbe(bookID models.BookID, baseURLs ...string) {
	fixture.expected.Probes[bookID] = ProbeBook{BookID: bookID, Word: "word" + bookID.String()}
	for _, baseURL := range baseURLs {
		fixture.searcher.show(baseURL, bookID)
	}
}

func (fixture *reconcileFixture) reconcile(t *testing.T, instances ReadyInstanceLister) (ReconcileReport, error) {
	t.Helper()
	reconciler, err := NewReconciler(fakeLedger{records: fixture.records}, fixture.store, fixture.publication, instances,
		fixture.searcher, ReconcileSettings{Workers: 3, ResultLimit: 100})
	if err != nil {
		t.Fatalf("NewReconciler: %v", err)
	}
	return reconciler.Reconcile(context.Background(), fixture.expected)
}

func classesOf(report ReconcileReport) map[models.BookID]string {
	classes := map[models.BookID]string{}
	for _, check := range report.Books {
		classes[check.BookID] = check.Class
	}
	return classes
}

func TestReconcileClassifiesEveryBookOfTheTaskList(t *testing.T) {
	fixture := newReconcileFixture()
	for bookID := models.BookID(1); bookID <= 7; bookID++ {
		fixture.addIntact(bookID, 1)
	}
	fixture.addProbe(1, "http://a", "http://b")
	delete(fixture.store.books, 2)
	fixture.store.books[3] = models.Book{ID: 3, Header: bookOf(3).Header, Body: "a different body"}
	fixture.store.errors[4] = fmt.Errorf("%w: it does not match its completion marker", models.ErrBookCorrupt)
	fixture.publication.unpublished[5] = true
	fixture.addIntact(6, 2)
	fixture.addProbe(6, "http://a")
	fixture.store.errors[7] = errors.New("connection refused")
	fixture.records = append(fixture.records,
		TaskRecord{Kind: tasks.KindIngest, BookID: 8, State: tasks.StateFailed, Attempts: 3, LastError: "HTTP 404"},
		TaskRecord{Kind: tasks.KindIngest, BookID: 9, State: tasks.StateDone, Attempts: 1},
		TaskRecord{Kind: tasks.KindIndex, BookID: 9, State: tasks.StateClaimed, Attempts: 1})
	fixture.store.books[9] = bookOf(9)
	fixture.store.books[99] = bookOf(99)
	fixture.searcher.versions["http://a"] = "4"

	report, err := fixture.reconcile(t, readyInstances(instanceA, instanceB))

	if !errors.Is(err, ErrIntegrityBreach) {
		t.Fatalf("Reconcile error = %v, want ErrIntegrityBreach", err)
	}
	want := map[models.BookID]string{1: ClassIntact, 2: ClassLost, 3: ClassCorrupt, 4: ClassCorrupt, 5: ClassUnpublished,
		6: ClassNotVisible, 7: ClassInaccessible, 8: ClassFailed, 9: ClassInProgress}
	if got := classesOf(report); !reflect.DeepEqual(got, want) {
		t.Fatalf("classes = %v, want %v", got, want)
	}
	if report.Counts[ClassCorrupt] != 2 || report.StoredBooks != 8 || !slices.Equal(report.Unlisted, []models.BookID{99}) {
		t.Fatalf("counts %v, %d stored, unlisted %v; want 2 corrupt, 8 stored and book 99 unlisted",
			report.Counts, report.StoredBooks, report.Unlisted)
	}
	if len(report.Retried) != 2 || report.Retried[0].BookID != 6 || report.Retried[1].BookID != 8 {
		t.Fatalf("retried = %+v, want the index task of book 6 and the ingest task of book 8", report.Retried)
	}
	if !reflect.DeepEqual(report.IndexVersions, map[string][]string{instanceA.ID: {"4"}}) {
		t.Fatalf("index versions = %v, want 4 from instance a and none from instance b", report.IndexVersions)
	}
}

func TestReconcilePassesWhenNoAcknowledgedWorkIsMissing(t *testing.T) {
	fixture := newReconcileFixture()
	fixture.addIntact(1, 1)
	fixture.addProbe(1, "http://a")
	fixture.records = append(fixture.records, TaskRecord{Kind: tasks.KindIngest, BookID: 2, State: tasks.StateClaimed, Attempts: 2})

	report, err := fixture.reconcile(t, readyInstances(instanceA))

	if err != nil || report.Breached() {
		t.Fatalf("Reconcile = %v with counts %v, want no breach", err, report.Counts)
	}
	if report.Counts[ClassIntact] != 1 || report.Counts[ClassInProgress] != 1 {
		t.Fatalf("counts = %v, want one intact and one in progress", report.Counts)
	}
}

func TestReconcileMarksProbedBooksInaccessibleWhenConsulIsUnreachable(t *testing.T) {
	fixture := newReconcileFixture()
	fixture.addIntact(1, 1)
	fixture.addProbe(1, "http://a")
	unreachable := instanceListFunc(func(context.Context) ([]SearchInstance, error) { return nil, errors.New("consul down") })

	report, err := fixture.reconcile(t, unreachable)

	if err != nil || classesOf(report)[1] != ClassInaccessible {
		t.Fatalf("Reconcile = %v with classes %v, want book 1 inaccessible and no breach", err, classesOf(report))
	}
}

func TestReconcileListsBooksWithoutAnExpectedDigest(t *testing.T) {
	fixture := newReconcileFixture()
	fixture.addIntact(1, 1)
	delete(fixture.expected.Digests, 1)

	report, err := fixture.reconcile(t, readyInstances())

	if err != nil || !slices.Equal(report.UncheckedDigests, []models.BookID{1}) || classesOf(report)[1] != ClassIntact {
		t.Fatalf("Reconcile = %v, unchecked %v; want book 1 intact with its digest unchecked", err, report.UncheckedDigests)
	}
}

func TestReconcileNeedsTheTaskList(t *testing.T) {
	reconciler, err := NewReconciler(fakeLedger{err: errors.New("no primary")}, fakeStore{}, &fakePublication{},
		readyInstances(), newFakeSearcher(), ReconcileSettings{Workers: 1, ResultLimit: 100})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := reconciler.Reconcile(context.Background(), ReconcileExpectations{}); err == nil || errors.Is(err, ErrIntegrityBreach) {
		t.Fatalf("Reconcile error = %v, want the task list error", err)
	}
}
