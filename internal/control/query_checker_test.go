package control

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"boogle-engine/internal/models"
	"boogle-engine/internal/oracle"
)

type fakeQuerySearcher struct {
	answers map[string]QueryAnswer
	failure error
	limits  []int
}

func (searcher *fakeQuerySearcher) SearchQuery(_ context.Context, query string, limit int) (QueryAnswer, error) {
	searcher.limits = append(searcher.limits, limit)
	if searcher.failure != nil {
		return QueryAnswer{}, searcher.failure
	}
	return searcher.answers[query], nil
}

func testExpectations() oracle.Expectations {
	return oracle.Expectations{
		Sets:  []string{"smoke"},
		Books: []models.BookID{1, 2, 3},
		Limit: 2,
		Queries: []oracle.Answer{
			{Query: "ship", Total: 3, Results: []oracle.Hit{{BookID: 2, Score: 3}, {BookID: 1, Score: 1}}},
			{Query: "zzzzqx", Total: 0, Results: []oracle.Hit{}},
		},
	}
}

func newTestQueryChecker(t *testing.T, searcher QuerySearcher) QueryChecker {
	t.Helper()
	checker, err := NewQueryChecker(searcher)
	if err != nil {
		t.Fatalf("NewQueryChecker: %v", err)
	}
	return checker
}

func TestQueryCheckPassesWhenEveryAnswerMatches(t *testing.T) {
	searcher := &fakeQuerySearcher{answers: map[string]QueryAnswer{
		"ship":   {Total: 3, BookIDs: []models.BookID{2, 1}, RequestID: "r1", ServedBy: "lab-pc-2"},
		"zzzzqx": {Total: 0, BookIDs: []models.BookID{}},
	}}
	report, err := newTestQueryChecker(t, searcher).Check(context.Background(), testExpectations())
	if err != nil || report.Checked != 2 || len(report.Mismatched) != 0 {
		t.Fatalf("report %+v, error %v; want 2 checked and none mismatched", report, err)
	}
	if !reflect.DeepEqual(searcher.limits, []int{2, 2}) {
		t.Fatalf("limits sent %v, want the file's limit for every query", searcher.limits)
	}
}

func TestQueryCheckReportsWrongOrderAndWrongTotal(t *testing.T) {
	searcher := &fakeQuerySearcher{answers: map[string]QueryAnswer{
		"ship":   {Total: 3, BookIDs: []models.BookID{1, 2}},
		"zzzzqx": {Total: 1, BookIDs: []models.BookID{}},
	}}
	report, err := newTestQueryChecker(t, searcher).Check(context.Background(), testExpectations())
	if !errors.Is(err, ErrQueriesMismatch) {
		t.Fatalf("error = %v, want ErrQueriesMismatch", err)
	}
	if !reflect.DeepEqual(report.Mismatched, []string{"ship", "zzzzqx"}) {
		t.Fatalf("mismatched = %v, want both queries", report.Mismatched)
	}
}

func TestQueryCheckStopsWhenTheSearchAPIFails(t *testing.T) {
	failure := errors.New("gateway unreachable")
	report, err := newTestQueryChecker(t, &fakeQuerySearcher{failure: failure}).Check(context.Background(), testExpectations())
	if !errors.Is(err, failure) || report.Checked != 0 {
		t.Fatalf("report %+v, error %v; want the search error and nothing checked", report, err)
	}
}

func TestNewQueryCheckerNeedsASearcher(t *testing.T) {
	if _, err := NewQueryChecker(nil); !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("error = %v, want ErrMissingDependency", err)
	}
}
