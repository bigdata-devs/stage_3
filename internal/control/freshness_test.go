package control

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

var (
	instanceA = SearchInstance{ID: "search-a", Node: "pc-a", BaseURL: "http://a"}
	instanceB = SearchInstance{ID: "search-b", Node: "pc-b", BaseURL: "http://b"}
)

type fakeInstances struct {
	mutex     sync.Mutex
	instances []SearchInstance
}

func (fake *fakeInstances) ReadySearchInstances(context.Context) ([]SearchInstance, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]SearchInstance{}, fake.instances...), nil
}

type fakeSearcher struct {
	mutex    sync.Mutex
	visible  map[string][]models.BookID
	queries  map[string]int
	failing  map[string]bool
	versions map[string]string
}

func newFakeSearcher() *fakeSearcher {
	return &fakeSearcher{visible: map[string][]models.BookID{}, queries: map[string]int{}, failing: map[string]bool{},
		versions: map[string]string{}}
}

func (fake *fakeSearcher) SearchInstance(_ context.Context, baseURL string, _ string, limit int) (QueryAnswer, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.queries[baseURL]++
	if fake.failing[baseURL] {
		return QueryAnswer{}, errors.New("connection refused")
	}
	if limit != 100 {
		return QueryAnswer{}, errors.New("unexpected limit")
	}
	return QueryAnswer{BookIDs: append([]models.BookID{}, fake.visible[baseURL]...), IndexVersion: fake.versions[baseURL]}, nil
}

func (fake *fakeSearcher) show(baseURL string, bookIDs ...models.BookID) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.visible[baseURL] = append(fake.visible[baseURL], bookIDs...)
}

func (fake *fakeSearcher) queriesTo(baseURL string) int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.queries[baseURL]
}

func newTestProbe(t *testing.T, board *fakeBoard, instances *fakeInstances, searcher *fakeSearcher, perInstance int) FreshnessProbe {
	t.Helper()
	probe, err := NewFreshnessProbe(board, instances, searcher,
		FreshnessSettings{Interval: time.Millisecond, QueriesPerInstance: perInstance, ResultLimit: 100})
	if err != nil {
		t.Fatalf("NewFreshnessProbe: %v", err)
	}
	return probe
}

func probeBooks(bookIDs ...models.BookID) []ProbeBook {
	books := []ProbeBook{}
	for _, bookID := range bookIDs {
		books = append(books, ProbeBook{BookID: bookID, Word: "word" + bookID.String(), Postings: 100})
	}
	return books
}

func indexEverySubmittedBook(board *fakeBoard) {
	for bookID, pipeline := range board.pipelines {
		if pipeline.Ingest.State == tasks.StatePending {
			board.pipelines[bookID] = indexed
		}
	}
}

func TestFreshnessProbeWaitsUntilEveryReadyInstanceReturnsTheBook(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
	searcher := newFakeSearcher()
	searcher.show("http://a", 7, 8)
	rounds := 0
	board.onRead = func(board *fakeBoard) {
		indexEverySubmittedBook(board)
		if rounds++; rounds == 5 {
			searcher.show("http://b", 7, 8)
		}
	}
	instances := &fakeInstances{instances: []SearchInstance{instanceA, instanceB}}

	report, err := newTestProbe(t, board, instances, searcher, 4).Run(context.Background(), "scaling-1", probeBooks(7, 8))

	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, book := range report.Books {
		seenOnA, seenOnB := book.VisibleAt[instanceA.ID], book.VisibleAt[instanceB.ID]
		if seenOnA.IsZero() || !seenOnB.After(seenOnA) || !book.AllVisibleAt.Equal(seenOnB) {
			t.Fatalf("book %d seen on a at %v, on b at %v, on every instance at %v", book.BookID, seenOnA, seenOnB, book.AllVisibleAt)
		}
	}
	if summary := report.Summary(); summary.Visible != 2 || len(summary.NeverVisible) != 0 {
		t.Fatalf("summary = %+v, want both books visible", summary)
	}
	if report.Nodes[instanceB.ID] != "pc-b" {
		t.Fatalf("nodes = %v, want the node of every instance", report.Nodes)
	}
}

func TestFreshnessProbeCapsTheQueriesOfAnInstanceUntilItShowsABook(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
	searcher := newFakeSearcher()
	perRound := []int{}
	board.onRead = func(board *fakeBoard) {
		indexEverySubmittedBook(board)
		perRound = append(perRound, searcher.queriesTo("http://a"))
		if len(perRound) == 4 {
			searcher.show("http://a", 1, 2, 3, 4, 5, 6)
		}
	}
	instances := &fakeInstances{instances: []SearchInstance{instanceA}}

	_, err := newTestProbe(t, board, instances, searcher, 2).Run(context.Background(), "scaling-1", probeBooks(1, 2, 3, 4, 5, 6))

	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	sent := []int{}
	for round := 2; round < len(perRound); round++ {
		sent = append(sent, perRound[round]-perRound[round-1])
	}
	sent = append(sent, searcher.queriesTo("http://a")-perRound[len(perRound)-1])
	if !slices.Equal(sent, []int{2, 2, 2, 4}) {
		t.Fatalf("queries per round = %v, want 2 while nothing is visible, then the 4 still pending after the first hit", sent)
	}
}

func TestFreshnessProbeStopsQueryingAnInstanceThatFails(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
	board.onRead = indexEverySubmittedBook
	searcher := newFakeSearcher()
	searcher.failing["http://b"] = true
	instances := &fakeInstances{instances: []SearchInstance{instanceA, instanceB}}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	report, err := newTestProbe(t, board, instances, searcher, 4).Run(ctx, "fault-1", probeBooks(1, 2, 3))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run error = %v, want context.DeadlineExceeded", err)
	}
	if report.QueryErrors == 0 || report.QueryErrors != searcher.queriesTo("http://b") {
		t.Fatalf("%d query errors for %d queries to the failing instance, want one query per round", report.QueryErrors,
			searcher.queriesTo("http://b"))
	}
	if summary := report.Summary(); !slices.Equal(summary.NeverVisible, []models.BookID{1, 2, 3}) {
		t.Fatalf("never visible = %v, want every indexed book", summary.NeverVisible)
	}
}

func TestFreshnessProbeSettlesFailedBooks(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
	board.onRead = func(board *fakeBoard) {
		if board.pipelines[9].Ingest.State == tasks.StatePending {
			board.pipelines[9] = rejected
		}
	}
	instances := &fakeInstances{instances: []SearchInstance{instanceA}}

	report, err := newTestProbe(t, board, instances, newFakeSearcher(), 4).Run(context.Background(), "fault-2", probeBooks(9))

	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if summary := report.Summary(); summary.Failed != 1 || summary.Indexed != 0 {
		t.Fatalf("summary = %+v, want one failed book", summary)
	}
}

func TestFreshnessProbeSubmitsAtItsSubmissionMoment(t *testing.T) {
	for _, test := range []struct {
		name    string
		delay   time.Duration
		atLeast time.Duration
	}{
		{"moment ahead", 30 * time.Millisecond, 30 * time.Millisecond},
		{"moment already passed", -time.Second, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
			board.onRead = indexEverySubmittedBook
			searcher := newFakeSearcher()
			searcher.show("http://a", 3)
			started := time.Now()
			probe, err := NewFreshnessProbe(board, &fakeInstances{instances: []SearchInstance{instanceA}}, searcher,
				FreshnessSettings{Interval: time.Millisecond, QueriesPerInstance: 4, ResultLimit: 100,
					SubmitAt: started.Add(test.delay)})
			if err != nil {
				t.Fatal(err)
			}

			report, err := probe.Run(context.Background(), "fault-1", probeBooks(3))

			if err != nil || len(board.submitted) != 1 {
				t.Fatalf("Run: %v, submitted %v; want book 3 submitted", err, board.submitted)
			}
			if waited := report.StartedAt.Sub(started); waited < test.atLeast || waited > test.atLeast+time.Second {
				t.Fatalf("submitted %s after the start, want about %s", waited, test.atLeast)
			}
		})
	}
}

func TestFreshnessProbeKeepsWatchingForItsHoldOnceEveryBookIsVisible(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{})
	rounds := 0
	board.onRead = func(board *fakeBoard) {
		indexEverySubmittedBook(board)
		rounds++
	}
	searcher := newFakeSearcher()
	searcher.show("http://a", 3)
	probe, err := NewFreshnessProbe(board, &fakeInstances{instances: []SearchInstance{instanceA}}, searcher,
		FreshnessSettings{Interval: time.Millisecond, QueriesPerInstance: 4, ResultLimit: 100, Hold: 40 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background(), "fault-1", probeBooks(3))

	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.SettledAt.IsZero() || report.FinishedAt.Sub(report.StartedAt) < 40*time.Millisecond || rounds < 3 {
		t.Fatalf("settled at %v, ran %s in %d rounds; want it settled and watching for the 40ms hold",
			report.SettledAt, report.FinishedAt.Sub(report.StartedAt), rounds)
	}
	if !report.SettledAt.Before(report.FinishedAt) {
		t.Fatalf("settled at %v, finished at %v: the hold should keep it running after the book is visible",
			report.SettledAt, report.FinishedAt)
	}
}

func TestFreshnessProbeRefusesABookAlreadyOnTheTaskList(t *testing.T) {
	board := newFakeBoard(map[models.BookID]tasks.Pipeline{5: indexed})

	_, err := newTestProbe(t, board, &fakeInstances{}, newFakeSearcher(), 4).Run(context.Background(), "scaling-1", probeBooks(4, 5))

	if !errors.Is(err, ErrBatchAlreadyListed) || len(board.submitted) != 0 {
		t.Fatalf("Run error = %v with %v submitted, want ErrBatchAlreadyListed and nothing submitted", err, board.submitted)
	}
}

func TestFreshnessSummaryUsesTheProbeTimings(t *testing.T) {
	start := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	at := func(seconds float64) time.Time { return start.Add(time.Duration(seconds * float64(time.Second))) }
	report := FreshnessReport{StartedAt: start, Queries: 12, QueryErrors: 1, Books: []BookFreshness{
		{BookID: 1, Postings: 300, IngestedAt: at(1), IndexStartedAt: at(2), IndexedAt: at(3), AllVisibleAt: at(3.5)},
		{BookID: 2, Postings: 500, IngestedAt: at(2), IndexStartedAt: at(3), IndexedAt: at(6), AllVisibleAt: at(7)},
		{BookID: 3, Postings: 200, IngestedAt: at(4), IndexStartedAt: at(5), IndexedAt: at(6)},
		{BookID: 4, Failed: true},
	}}

	summary := report.Summary()

	want := FreshnessSummary{Books: 4, Ingested: 3, Indexed: 3, Visible: 2, Failed: 1, NeverVisible: []models.BookID{3},
		FreshnessMedian: 500 * time.Millisecond, FreshnessP95: time.Second, FreshnessMax: time.Second,
		IngestBooksPerSecond: 0.75, IndexPostingsPerSecond: 250, Queries: 12, QueryErrors: 1}
	if !reflect.DeepEqual(summary, want) {
		t.Fatalf("summary = %+v, want %+v", summary, want)
	}
}

func TestObserveTakesTheIndexStartFromTheStepWhenTheClaimWasMissed(t *testing.T) {
	book := BookFreshness{}
	observedAt := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)

	book.observe(tasks.Pipeline{Ingest: done, Index: tasks.Step{State: tasks.StateDone, Elapsed: 2 * time.Second}}, observedAt)

	if !book.IndexedAt.Equal(observedAt) || !book.IndexStartedAt.Equal(observedAt.Add(-2*time.Second)) {
		t.Fatalf("indexed at %v and started at %v, want %v and two seconds before", book.IndexedAt, book.IndexStartedAt, observedAt)
	}
}
