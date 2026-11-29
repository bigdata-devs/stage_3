package memindex

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"boogle-engine/internal/models"
	"boogle-engine/internal/search"
)

// ErrInvalidSearch means a search came without terms, with an empty term, or with a negative
// offset, a limit below 1 or a negative year.
var ErrInvalidSearch = errors.New("invalid search")

var (
	_ search.Index        = (*Index)(nil)
	_ search.CatalogStore = (*Index)(nil)
)

// Index answers the search and catalog ports from one snapshot held in memory, with the same
// results the MongoDB datamart gives for the same index version. It never changes after New, so
// any number of requests may use it at once.
type Index struct {
	version      int
	books        map[models.BookID]models.BookMetadata
	postings     map[string][]compactPosting
	postingCount int
}

type compactPosting struct {
	bookID    uint32
	frequency uint32
}

type match struct {
	bookID models.BookID
	score  int
}

// New builds the in-memory index of a snapshot. Postings of books the snapshot does not list as
// published are left out, as the datamart leaves them out of every answer.
func New(snapshot Snapshot) *Index {
	index := &Index{
		version:  snapshot.IndexVersion,
		books:    make(map[models.BookID]models.BookMetadata, len(snapshot.Books)),
		postings: make(map[string][]compactPosting, len(snapshot.Terms)),
	}
	for _, book := range snapshot.Books {
		index.books[book.BookID] = book
	}
	for _, term := range snapshot.Terms {
		index.addTerm(term)
	}
	return index
}

func (index *Index) addTerm(term TermPostings) {
	kept := make([]compactPosting, 0, len(term.Postings))
	for _, posting := range term.Postings {
		if _, published := index.books[posting.BookID]; published {
			kept = append(kept, compactPosting{bookID: uint32(posting.BookID), frequency: uint32(posting.Frequency)})
		}
	}
	if len(kept) == 0 {
		return
	}
	index.postings[term.Term] = append(index.postings[term.Term], kept...)
	index.postingCount += len(kept)
}

// Version returns the index version of the snapshot this index was built from.
func (index *Index) Version() int {
	return index.version
}

// BookCount returns the number of published books in the index.
func (index *Index) BookCount() int {
	return len(index.books)
}

// TermCount returns the number of distinct terms in the index.
func (index *Index) TermCount() int {
	return len(index.postings)
}

// PostingCount returns the number of (term, book) pairs in the index.
func (index *Index) PostingCount() int {
	return index.postingCount
}

// Search returns the books that contain every distinct term of the query and pass its author,
// language and year filters, ranked by the sum of their term frequencies, ties broken by ascending
// book ID, together with the total before pagination.
func (index *Index) Search(_ context.Context, query search.Query) (search.Page, error) {
	if err := validate(query); err != nil {
		return search.Page{}, err
	}
	matches := index.filtered(index.matching(distinctTerms(query.Terms)), query.Filters)
	slices.SortFunc(matches, byRelevance)
	return search.Page{Total: len(matches), Books: index.page(matches, query.Offset, query.Limit)}, nil
}

func validate(query search.Query) error {
	switch {
	case len(query.Terms) == 0:
		return fmt.Errorf("%w: at least one term is required", ErrInvalidSearch)
	case slices.Contains(query.Terms, ""):
		return fmt.Errorf("%w: terms must not be empty", ErrInvalidSearch)
	case query.Offset < 0:
		return fmt.Errorf("%w: offset must not be negative", ErrInvalidSearch)
	case query.Limit < 1:
		return fmt.Errorf("%w: limit must be at least 1", ErrInvalidSearch)
	case query.Filters.Year < 0:
		return fmt.Errorf("%w: year must not be negative", ErrInvalidSearch)
	}
	return nil
}

func distinctTerms(terms []string) []string {
	distinct := make([]string, 0, len(terms))
	for _, term := range terms {
		if !slices.Contains(distinct, term) {
			distinct = append(distinct, term)
		}
	}
	return distinct
}

func (index *Index) matching(terms []string) []match {
	scores := map[models.BookID]int{}
	matchedTerms := map[models.BookID]int{}
	for _, term := range terms {
		for _, posting := range index.postings[term] {
			bookID := models.BookID(posting.bookID)
			scores[bookID] += int(posting.frequency)
			matchedTerms[bookID]++
		}
	}
	matches := []match{}
	for bookID, matched := range matchedTerms {
		if matched == len(terms) {
			matches = append(matches, match{bookID: bookID, score: scores[bookID]})
		}
	}
	return matches
}

func (index *Index) filtered(matches []match, filters search.Filters) []match {
	kept := make([]match, 0, len(matches))
	for _, candidate := range matches {
		if passesFilters(index.books[candidate.bookID], filters) {
			kept = append(kept, candidate)
		}
	}
	return kept
}

func passesFilters(book models.BookMetadata, filters search.Filters) bool {
	return hasAuthor(book.Author, filters.Author) &&
		hasLanguage(book.Language, filters.Language) &&
		hasYear(book.PublicationYear, filters.Year)
}

func hasAuthor(author, wanted string) bool {
	return wanted == "" || strings.Contains(lowerASCII(author), strings.ToLower(wanted))
}

func hasLanguage(languages, wanted string) bool {
	if wanted == "" {
		return true
	}
	for _, code := range strings.Split(lowerASCII(languages), ",") {
		if strings.TrimSpace(code) == strings.ToLower(wanted) {
			return true
		}
	}
	return false
}

func hasYear(year, wanted int) bool {
	return wanted == 0 || year == wanted
}

func lowerASCII(text string) string {
	return strings.Map(func(character rune) rune {
		if 'A' <= character && character <= 'Z' {
			return character + ('a' - 'A')
		}
		return character
	}, text)
}

func byRelevance(first, second match) int {
	if first.score != second.score {
		return cmp.Compare(second.score, first.score)
	}
	return cmp.Compare(first.bookID, second.bookID)
}

func (index *Index) page(matches []match, offset, limit int) []models.BookMetadata {
	books := []models.BookMetadata{}
	if offset >= len(matches) {
		return books
	}
	end := min(offset+limit, len(matches))
	for _, selected := range matches[offset:end] {
		books = append(books, index.books[selected.bookID])
	}
	return books
}

// PublishedBook returns the metadata of a published book of the snapshot.
func (index *Index) PublishedBook(_ context.Context, bookID models.BookID) (models.BookMetadata, bool, error) {
	book, found := index.books[bookID]
	return book, found, nil
}

// DistinctFilterValues returns the distinct stored language lists and publication years of the
// published books, unfiltered and sorted ascending, as the datamart's distinct query returns them.
func (index *Index) DistinctFilterValues(_ context.Context) (search.StoredFilterValues, error) {
	languages := []string{}
	years := []int{}
	for _, book := range index.books {
		if !slices.Contains(languages, book.Language) {
			languages = append(languages, book.Language)
		}
		if !slices.Contains(years, book.PublicationYear) {
			years = append(years, book.PublicationYear)
		}
	}
	slices.Sort(languages)
	slices.Sort(years)
	return search.StoredFilterValues{LanguageLists: languages, Years: years}, nil
}
