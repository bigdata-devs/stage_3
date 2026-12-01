package control

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"boogle-engine/internal/logctx"
	"boogle-engine/internal/models"
	"boogle-engine/internal/oracle"
)

// ErrQueriesMismatch means at least one query returned something other than its expected answer.
var ErrQueriesMismatch = errors.New("search answers differ from the expected results")

// QueryCheckReport counts the checked queries and names the ones whose answer did not match.
type QueryCheckReport struct {
	Checked    int
	Mismatched []string
}

// QueryChecker sends every query of an expected-results file to the search API and compares the
// total and the ordered book IDs of each answer with the expected ones (DECISIONS.md #23).
type QueryChecker struct {
	searcher QuerySearcher
}

// NewQueryChecker returns a checker that queries through searcher.
func NewQueryChecker(searcher QuerySearcher) (QueryChecker, error) {
	if searcher == nil {
		return QueryChecker{}, ErrMissingDependency
	}
	return QueryChecker{searcher: searcher}, nil
}

// Check runs every expected query in order. It logs one line per query with the request ID and
// the node that answered, and returns ErrQueriesMismatch when any answer differs.
func (checker QueryChecker) Check(ctx context.Context, expectations oracle.Expectations) (QueryCheckReport, error) {
	report := QueryCheckReport{Mismatched: []string{}}
	for _, expected := range expectations.Queries {
		matched, err := checker.checkOne(ctx, expected, expectations.Limit)
		if err != nil {
			return report, err
		}
		report.Checked++
		if !matched {
			report.Mismatched = append(report.Mismatched, expected.Query)
		}
	}
	slog.InfoContext(ctx, "[CONTROL] query check finished", "checked", report.Checked,
		"mismatched", len(report.Mismatched), "sets", expectations.Sets, "books", len(expectations.Books))
	if len(report.Mismatched) > 0 {
		return report, fmt.Errorf("%d of %d queries: %w", len(report.Mismatched), report.Checked, ErrQueriesMismatch)
	}
	return report, nil
}

func (checker QueryChecker) checkOne(ctx context.Context, expected oracle.Answer, limit int) (bool, error) {
	got, err := checker.searcher.SearchQuery(ctx, expected.Query, limit)
	if err != nil {
		return false, fmt.Errorf("query %q: %w", expected.Query, err)
	}
	ctx = logctx.With(ctx, "request_id", got.RequestID, "served_by", got.ServedBy, "index_version", got.IndexVersion)
	wantIDs := expectedBookIDs(expected)
	if got.Total == expected.Total && slices.Equal(got.BookIDs, wantIDs) {
		slog.InfoContext(ctx, "[CONTROL] query matches", "query", expected.Query, "total", got.Total)
		return true, nil
	}
	slog.WarnContext(ctx, "[CONTROL] query differs", "query", expected.Query,
		"want_total", expected.Total, "got_total", got.Total, "want_ids", wantIDs, "got_ids", got.BookIDs)
	return false, nil
}

func expectedBookIDs(answer oracle.Answer) []models.BookID {
	bookIDs := make([]models.BookID, 0, len(answer.Results))
	for _, hit := range answer.Results {
		bookIDs = append(bookIDs, hit.BookID)
	}
	return bookIDs
}
