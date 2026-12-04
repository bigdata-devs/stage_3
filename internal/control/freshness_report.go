package control

import (
	"math"
	"slices"
	"time"

	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

// BookFreshness holds the timings of one book of a batch, all read on the probe's clock: when its
// ingest step was seen done, when its index step was seen claimed (or, if it finished between two
// rounds, the time it was seen done minus the step's duration), when it was seen indexed, when
// each instance first returned it, and when every ready instance did.
type BookFreshness struct {
	BookID         models.BookID
	Word           string
	Postings       int
	IngestedAt     time.Time
	IndexStartedAt time.Time
	IndexedAt      time.Time
	AllVisibleAt   time.Time
	VisibleAt      map[string]time.Time
	Failed         bool
}

// Freshness is the time from the book being indexed to every ready instance returning it, or zero
// while either has not happened.
func (book BookFreshness) Freshness() time.Duration {
	if book.AllVisibleAt.IsZero() || !book.isIndexed() {
		return 0
	}
	return book.AllVisibleAt.Sub(book.IndexedAt)
}

func (book BookFreshness) isIndexed() bool {
	return !book.IndexedAt.IsZero()
}

func (book *BookFreshness) observe(pipeline tasks.Pipeline, observedAt time.Time) bool {
	if book.IngestedAt.IsZero() && pipeline.Ingest.State == tasks.StateDone {
		book.IngestedAt = observedAt
	}
	if book.IndexStartedAt.IsZero() && pipeline.Index.State == tasks.StateClaimed {
		book.IndexStartedAt = observedAt
	}
	book.Failed = pipeline.Outcome() == tasks.OutcomeFailed
	if book.isIndexed() || pipeline.Outcome() != tasks.OutcomeIndexed {
		return false
	}
	book.IndexedAt = observedAt
	if book.IndexStartedAt.IsZero() {
		book.IndexStartedAt = observedAt.Add(-pipeline.Index.Elapsed)
	}
	return true
}

func (book BookFreshness) latestSighting(instances []SearchInstance) (time.Time, bool) {
	latest := time.Time{}
	for _, instance := range instances {
		seenAt := book.VisibleAt[instance.ID]
		if seenAt.IsZero() {
			return time.Time{}, false
		}
		if seenAt.After(latest) {
			latest = seenAt
		}
	}
	return latest, len(instances) > 0
}

// FreshnessReport is everything one probe run saw: the timings of each book, when every book was
// first failed or visible on every ready instance (SettledAt, zero if never), the node of every
// instance that was ready at some point, and how many probe queries it sent and how many failed.
type FreshnessReport struct {
	Batch       string
	StartedAt   time.Time
	SettledAt   time.Time
	FinishedAt  time.Time
	Books       []BookFreshness
	Nodes       map[string]string
	Queries     int
	QueryErrors int
}

func newFreshnessReport(batch string, books []ProbeBook, startedAt time.Time) FreshnessReport {
	report := FreshnessReport{Batch: batch, StartedAt: startedAt, Books: make([]BookFreshness, 0, len(books)),
		Nodes: map[string]string{}}
	for _, book := range books {
		report.Books = append(report.Books, BookFreshness{BookID: book.BookID, Word: book.Word, Postings: book.Postings,
			VisibleAt: map[string]time.Time{}})
	}
	return report
}

func (report *FreshnessReport) markSettled(settledAt time.Time) {
	if report.SettledAt.IsZero() {
		report.SettledAt = settledAt
	}
}

func (report FreshnessReport) heldFor(hold time.Duration, roundAt time.Time) bool {
	return !report.SettledAt.IsZero() && roundAt.Sub(report.StartedAt) >= hold
}

func (report FreshnessReport) settled() bool {
	for _, book := range report.Books {
		if !book.Failed && book.AllVisibleAt.IsZero() {
			return false
		}
	}
	return true
}

// FreshnessSummary condenses a report into the batch figures of DECISIONS.md #28. NeverVisible
// lists the books indexed but not returned by every ready instance when the run ended. Ingestion
// counts books ingested per second from the submission; indexing counts postings indexed per
// second from the first index claim to the last book indexed.
type FreshnessSummary struct {
	Books                  int
	Ingested               int
	Indexed                int
	Visible                int
	Failed                 int
	NeverVisible           []models.BookID
	FreshnessMedian        time.Duration
	FreshnessP95           time.Duration
	FreshnessMax           time.Duration
	IngestBooksPerSecond   float64
	IndexPostingsPerSecond float64
	Queries                int
	QueryErrors            int
}

// Summary computes the batch figures of the report.
func (report FreshnessReport) Summary() FreshnessSummary {
	summary := FreshnessSummary{Books: len(report.Books), NeverVisible: []models.BookID{}, Queries: report.Queries,
		QueryErrors: report.QueryErrors}
	freshness := []time.Duration{}
	for _, book := range report.Books {
		summary.count(book)
		if !book.AllVisibleAt.IsZero() && book.isIndexed() {
			freshness = append(freshness, book.Freshness())
		}
	}
	slices.Sort(freshness)
	summary.FreshnessMedian = percentile(freshness, 0.5)
	summary.FreshnessP95 = percentile(freshness, 0.95)
	summary.FreshnessMax = percentile(freshness, 1)
	summary.IngestBooksPerSecond = report.ingestRate()
	summary.IndexPostingsPerSecond = report.indexRate()
	return summary
}

func (summary *FreshnessSummary) count(book BookFreshness) {
	if !book.IngestedAt.IsZero() {
		summary.Ingested++
	}
	if book.Failed {
		summary.Failed++
	}
	if !book.isIndexed() {
		return
	}
	summary.Indexed++
	if book.AllVisibleAt.IsZero() {
		summary.NeverVisible = append(summary.NeverVisible, book.BookID)
		return
	}
	summary.Visible++
}

func percentile(sorted []time.Duration, share float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(share*float64(len(sorted)))) - 1
	return sorted[max(rank, 0)]
}

func (report FreshnessReport) ingestRate() float64 {
	ingested, last := 0, time.Time{}
	for _, book := range report.Books {
		if !book.IngestedAt.IsZero() {
			ingested++
			last = latestOf(last, book.IngestedAt)
		}
	}
	return perSecond(float64(ingested), last.Sub(report.StartedAt))
}

func (report FreshnessReport) indexRate() float64 {
	postings, first, last := 0, time.Time{}, time.Time{}
	for _, book := range report.Books {
		if !book.isIndexed() {
			continue
		}
		postings += book.Postings
		last = latestOf(last, book.IndexedAt)
		if first.IsZero() || book.IndexStartedAt.Before(first) {
			first = book.IndexStartedAt
		}
	}
	return perSecond(float64(postings), last.Sub(first))
}

func latestOf(current time.Time, candidate time.Time) time.Time {
	if candidate.After(current) {
		return candidate
	}
	return current
}

func perSecond(amount float64, elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 0
	}
	return amount / elapsed.Seconds()
}
