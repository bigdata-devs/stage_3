// Package oracle computes the expected answer of a search query from the corpus books themselves,
// without MongoDB or any search instance, so that what the cluster returns can be checked against
// an independent reference (DECISIONS.md #23). It applies the same tokenizer as indexing and
// search (inheritance H2) and the ranking rule of the public search API.
package oracle

import (
	"errors"
	"fmt"
	"sort"

	"boogle-engine/internal/indexer"
	"boogle-engine/internal/models"
)

// MaxQueryTerms mirrors the search API limit on distinct words in q.
const MaxQueryTerms = 10

// ErrInvalidQuery marks a query the search API rejects with 400.
var ErrInvalidQuery = errors.New("invalid query")

// Hit is one expected result: the book and its relevance score, the summed frequency of the
// query words in the book's body.
type Hit struct {
	BookID models.BookID `json:"book_id"`
	Score  int           `json:"score"`
}

// Answer is the expected response of GET /search for one query: every matching book counted in
// Total, and the first Limit hits in API order (score descending, then book ID ascending).
type Answer struct {
	Query   string   `json:"query"`
	Terms   []string `json:"terms"`
	Total   int      `json:"total"`
	Results []Hit    `json:"results"`
}

// ReferenceIndex is an in-memory inverted index of term frequencies built from book bodies.
type ReferenceIndex struct {
	postings map[string]map[models.BookID]int
	books    int
}

// NewReferenceIndex returns an empty reference index.
func NewReferenceIndex() *ReferenceIndex {
	return &ReferenceIndex{postings: map[string]map[models.BookID]int{}}
}

// Add indexes the body of a book with the indexing tokenizer.
func (index *ReferenceIndex) Add(book models.Book) {
	for _, term := range indexer.ProcessText(book.Body) {
		frequencies, found := index.postings[term]
		if !found {
			frequencies = map[models.BookID]int{}
			index.postings[term] = frequencies
		}
		frequencies[book.ID]++
	}
	index.books++
}

// Books returns how many books the index holds.
func (index *ReferenceIndex) Books() int {
	return index.books
}

// ProbeTerm is the word chosen to tell whether a search sees a book, and how many books hold it.
type ProbeTerm struct {
	Term  string
	Books int
}

// ProbeTerms returns, for every book of candidates that has one, the word that best tells whether
// a search sees that book: a word of the book held by at most maxBooks books, so that one page of
// maxBooks results holds them all, by as few books as possible, repeated most in that book, and the
// first in alphabetical order on a tie. Before the book is indexed a search of that word cannot
// return it; once it is, the book is among the hits. A book written outside the letters a-z may
// have no such word.
func (index *ReferenceIndex) ProbeTerms(candidates []models.BookID, maxBooks int) map[models.BookID]ProbeTerm {
	wanted := map[models.BookID]bool{}
	for _, bookID := range candidates {
		wanted[bookID] = true
	}
	best := map[models.BookID]probeCandidate{}
	for term, frequencies := range index.postings {
		if len(frequencies) > maxBooks {
			continue
		}
		for bookID, frequency := range frequencies {
			candidate := probeCandidate{term: term, books: len(frequencies), frequency: frequency}
			if current, found := best[bookID]; wanted[bookID] && (!found || candidate.beats(current)) {
				best[bookID] = candidate
			}
		}
	}
	probes := make(map[models.BookID]ProbeTerm, len(best))
	for bookID, candidate := range best {
		probes[bookID] = ProbeTerm{Term: candidate.term, Books: candidate.books}
	}
	return probes
}

type probeCandidate struct {
	term      string
	books     int
	frequency int
}

func (candidate probeCandidate) beats(other probeCandidate) bool {
	if candidate.books != other.books {
		return candidate.books < other.books
	}
	if candidate.frequency != other.frequency {
		return candidate.frequency > other.frequency
	}
	return candidate.term < other.term
}

// PostingCounts returns how many postings (distinct indexed words) each of bookIDs adds to the
// index, the unit of indexing throughput (DECISIONS.md #28).
func (index *ReferenceIndex) PostingCounts(bookIDs []models.BookID) map[models.BookID]int {
	counts := make(map[models.BookID]int, len(bookIDs))
	for _, bookID := range bookIDs {
		counts[bookID] = 0
	}
	for _, frequencies := range index.postings {
		for bookID := range frequencies {
			if _, wanted := counts[bookID]; wanted {
				counts[bookID]++
			}
		}
	}
	return counts
}

// Answer returns the expected answer to query with at most limit results.
func (index *ReferenceIndex) Answer(query string, limit int) (Answer, error) {
	terms, err := QueryTerms(query)
	if err != nil {
		return Answer{}, err
	}
	hits := index.rankedHits(terms)
	answer := Answer{Query: query, Terms: terms, Total: len(hits), Results: hits}
	if len(hits) > limit {
		answer.Results = hits[:limit]
	}
	return answer, nil
}

func (index *ReferenceIndex) rankedHits(terms []string) []Hit {
	if len(terms) == 0 {
		return []Hit{}
	}
	scores := map[models.BookID]int{}
	for bookID, frequency := range index.postings[terms[0]] {
		scores[bookID] = frequency
	}
	for _, term := range terms[1:] {
		scores = keepBooksWith(scores, index.postings[term])
	}
	hits := make([]Hit, 0, len(scores))
	for bookID, score := range scores {
		hits = append(hits, Hit{BookID: bookID, Score: score})
	}
	sort.Slice(hits, func(left, right int) bool { return ranksBefore(hits[left], hits[right]) })
	return hits
}

func keepBooksWith(scores map[models.BookID]int, frequencies map[models.BookID]int) map[models.BookID]int {
	kept := map[models.BookID]int{}
	for bookID, score := range scores {
		if frequency, found := frequencies[bookID]; found {
			kept[bookID] = score + frequency
		}
	}
	return kept
}

func ranksBefore(left Hit, right Hit) bool {
	if left.Score != right.Score {
		return left.Score > right.Score
	}
	return left.BookID < right.BookID
}

// QueryTerms splits q into its distinct indexable words exactly like the search API: words are
// runs of a-z, stop words, single letters and Roman numerals are dropped, repeats count once. A
// q with no word at all, or with more than MaxQueryTerms distinct words, is invalid.
func QueryTerms(query string) ([]string, error) {
	words := indexer.Tokenize(query)
	if len(words) == 0 {
		return nil, fmt.Errorf("%w: %q contains no word made of the letters a-z", ErrInvalidQuery, query)
	}
	terms := []string{}
	seen := map[string]bool{}
	for _, term := range indexer.Normalize(words) {
		if seen[term] {
			continue
		}
		seen[term] = true
		terms = append(terms, term)
	}
	if len(terms) > MaxQueryTerms {
		return nil, fmt.Errorf("%w: %q has more than %d distinct words", ErrInvalidQuery, query, MaxQueryTerms)
	}
	return terms, nil
}
