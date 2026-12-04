package oracle

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"boogle-engine/internal/models"
)

func newTestIndex() *ReferenceIndex {
	index := NewReferenceIndex()
	index.Add(models.Book{ID: 3, Body: "The whale, the whale! A white whale and a ship."})
	index.Add(models.Book{ID: 1, Body: "A ship at sea. The captain saw a whale."})
	index.Add(models.Book{ID: 2, Body: "Ship ship ship; the captain stayed ashore."})
	return index
}

func TestAnswerRanksByScoreThenBookID(t *testing.T) {
	answer, err := newTestIndex().Answer("ship", 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []Hit{{BookID: 2, Score: 3}, {BookID: 1, Score: 1}, {BookID: 3, Score: 1}}
	if answer.Total != 3 || !reflect.DeepEqual(answer.Results, want) {
		t.Fatalf("answer = %+v, want total 3 and %+v", answer, want)
	}
}

func TestAnswerMatchesEveryTermAndSumsFrequencies(t *testing.T) {
	answer, err := newTestIndex().Answer("Whale SHIP", 20)
	if err != nil {
		t.Fatal(err)
	}
	want := []Hit{{BookID: 3, Score: 4}, {BookID: 1, Score: 2}}
	if !reflect.DeepEqual(answer.Terms, []string{"whale", "ship"}) || !reflect.DeepEqual(answer.Results, want) {
		t.Fatalf("answer = %+v, want terms [whale ship] and %+v", answer, want)
	}
}

func TestAnswerCutsResultsAtLimitButCountsAll(t *testing.T) {
	answer, err := newTestIndex().Answer("ship", 2)
	if err != nil {
		t.Fatal(err)
	}
	if answer.Total != 3 || len(answer.Results) != 2 {
		t.Fatalf("total %d with %d results, want 3 with 2", answer.Total, len(answer.Results))
	}
}

func TestAnswerOfOnlyStopWordsIsEmpty(t *testing.T) {
	answer, err := newTestIndex().Answer("the and of", 20)
	if err != nil {
		t.Fatal(err)
	}
	if answer.Total != 0 || len(answer.Results) != 0 || len(answer.Terms) != 0 {
		t.Fatalf("answer = %+v, want no terms and no results", answer)
	}
}

func TestQueryTermsDropsRepeatsAndRejectsInvalidQueries(t *testing.T) {
	terms, err := QueryTerms("whale whale Moby-Dick")
	if err != nil || !reflect.DeepEqual(terms, []string{"whale", "moby", "dick"}) {
		t.Fatalf("terms = %v (%v), want [whale moby dick]", terms, err)
	}
	if _, err := QueryTerms("1813 ?!"); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("a query with no word gave %v, want ErrInvalidQuery", err)
	}
	if _, err := QueryTerms("aa bb cc dd ee ff gg hh jj kk ll"); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("eleven distinct words gave %v, want ErrInvalidQuery", err)
	}
}

func TestReadQueriesSkipsCommentsAndBlankLines(t *testing.T) {
	queries, err := ReadQueries(strings.NewReader("# header\n\nalice\n  sherlock holmes  \n# end\n"))
	if err != nil || !reflect.DeepEqual(queries, []string{"alice", "sherlock holmes"}) {
		t.Fatalf("queries = %v (%v)", queries, err)
	}
}

func TestExpectationsRoundTrip(t *testing.T) {
	answer, _ := newTestIndex().Answer("ship", 20)
	written := Expectations{Sets: []string{"smoke"}, Books: []models.BookID{1, 2, 3}, Limit: 20, Queries: []Answer{answer}}
	var buffer bytes.Buffer
	if err := WriteExpectations(&buffer, written); err != nil {
		t.Fatal(err)
	}
	read, err := ReadExpectations(&buffer)
	if err != nil || !reflect.DeepEqual(read, written) {
		t.Fatalf("read %+v (%v), want %+v", read, err, written)
	}
	if _, err := ReadExpectations(strings.NewReader(`{"limit":20,"queries":[]}`)); err == nil {
		t.Fatal("an expected-results file with no queries was accepted")
	}
}

func TestProbeTermsPreferWordsFewBooksHold(t *testing.T) {
	index := NewReferenceIndex()
	index.Add(models.Book{ID: 1, Body: "The whale and the ship; a compass."})
	index.Add(models.Book{ID: 2, Body: "Harpoon harpoon harpoon; whale, lighthouse, lighthouse."})
	index.Add(models.Book{ID: 3, Body: "A lighthouse, a compass and a whale."})
	index.Add(models.Book{ID: 4, Body: "Lighthouse lighthouse lighthouse, whale."})
	index.Add(models.Book{ID: 5, Body: "A whale."})
	probes := index.ProbeTerms([]models.BookID{2, 3, 4, 5}, 3)
	want := map[models.BookID]ProbeTerm{2: {Term: "harpoon", Books: 1}, 3: {Term: "compass", Books: 2},
		4: {Term: "lighthouse", Books: 3}}
	if !reflect.DeepEqual(probes, want) {
		t.Fatalf("probes = %v, want %v (whale is held by more than 3 books)", probes, want)
	}
}

func TestPostingCountsCountDistinctWordsPerBook(t *testing.T) {
	counts := newTestIndex().PostingCounts([]models.BookID{3, 2})
	want := map[models.BookID]int{3: 3, 2: 4}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("counts = %v, want %v (whale, white and ship; ship, captain, stayed and ashore)", counts, want)
	}
}
