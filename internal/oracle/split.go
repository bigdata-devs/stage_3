package oracle

import (
	"errors"
	"sort"
)

// ErrTooFewTerms marks an index with fewer than two terms, which cannot be split in two.
var ErrTooFewTerms = errors.New("an index needs at least two terms to be split")

// Split is a term that cuts the index in two by term order: Lower postings (word and book pairs)
// have a term that sorts before Term, and Upper postings have Term or a later one.
type Split struct {
	Term  string `json:"term"`
	Lower int    `json:"lower_postings"`
	Upper int    `json:"upper_postings"`
}

// BalancedSplit returns the term that leaves the two halves of the index with the closest number
// of postings, the first one on a tie. Terms compare byte by byte, as MongoDB compares the strings
// of a range shard key (DECISIONS.md #3).
func (index *ReferenceIndex) BalancedSplit() (Split, error) {
	terms := index.sortedTerms()
	if len(terms) < 2 {
		return Split{}, ErrTooFewTerms
	}
	total := index.postingCount()
	best := Split{}
	lower := len(index.postings[terms[0]])
	for _, term := range terms[1:] {
		candidate := Split{Term: term, Lower: lower, Upper: total - lower}
		if best.Term == "" || imbalance(candidate) < imbalance(best) {
			best = candidate
		}
		lower += len(index.postings[term])
	}
	return best, nil
}

func (index *ReferenceIndex) sortedTerms() []string {
	terms := make([]string, 0, len(index.postings))
	for term := range index.postings {
		terms = append(terms, term)
	}
	sort.Strings(terms)
	return terms
}

func (index *ReferenceIndex) postingCount() int {
	count := 0
	for _, books := range index.postings {
		count += len(books)
	}
	return count
}

func imbalance(split Split) int {
	if split.Lower > split.Upper {
		return split.Lower - split.Upper
	}
	return split.Upper - split.Lower
}
