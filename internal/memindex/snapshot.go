// Package memindex holds one published index version whole in memory, the Design A way of serving
// searches (DECISIONS.md #25): the snapshot of a version, its file format and the search and
// catalog ports answered from it.
package memindex

import "boogle-engine/internal/models"

// Snapshot is one published index version: its published books and, for every term, the books
// that contain it with the term's frequency in each.
type Snapshot struct {
	IndexVersion int
	Books        []models.BookMetadata
	Terms        []TermPostings
}

// TermPostings lists the published books that contain one term.
type TermPostings struct {
	Term     string
	Postings []Posting
}

// Posting is one (term, book) pair of the inverted index.
type Posting struct {
	BookID    models.BookID
	Frequency int
}

// PostingCount returns the number of (term, book) pairs in the snapshot.
func (snapshot Snapshot) PostingCount() int {
	count := 0
	for _, term := range snapshot.Terms {
		count += len(term.Postings)
	}
	return count
}
