package main

import (
	"reflect"
	"strings"
	"testing"

	"boogle-engine/internal/models"
	"boogle-engine/internal/oracle"
)

func TestReadVocabularySkipsCommentsAndKeepsWeights(t *testing.T) {
	entries, err := readVocabulary(strings.NewReader("# header\n\n10 love\n2  white   whale\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []vocabularyEntry{{query: "love", weight: 10}, {query: "white whale", weight: 2}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %+v, want %+v", entries, want)
	}
}

func TestReadVocabularyRejectsLinesWithoutAWeight(t *testing.T) {
	for _, line := range []string{"love", "0 love", "x love"} {
		if _, err := readVocabulary(strings.NewReader(line + "\n")); err == nil {
			t.Fatalf("line %q was accepted", line)
		}
	}
}

func TestMeasureQueriesBandsAndShards(t *testing.T) {
	index := oracle.NewReferenceIndex()
	for id, body := range []string{"whale ship sea", "whale ship", "whale sea", "whale"} {
		index.Add(models.Book{ID: models.BookID(id + 1), Body: body})
	}
	vocabulary := []vocabularyEntry{{"whale", 5}, {"ship", 3}, {"sea ship", 1}, {"zzzzqx", 1}, {"the", 1}}
	queries, err := measureQueries(index, 4, vocabulary, "sea")
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, query := range queries {
		got = append(got, query.Kind+"/"+query.Band+"/"+query.Shard)
	}
	want := []string{"word/common/upper", "word/common/upper", "phrase/mid/upper", "word/no_match/upper", "word/stop_word/none"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("kind/band/shard = %v, want %v", got, want)
	}
}

func TestShardOfComparesEveryTermWithTheSplitTerm(t *testing.T) {
	cases := map[string][]string{"lower": {"heart", "house"}, "upper": {"love", "sea"}, "both": {"house", "sea"}, "none": {}}
	for want, terms := range cases {
		if got := shardOf(terms, "lentement"); got != want {
			t.Fatalf("shardOf(%v) = %q, want %q", terms, got, want)
		}
	}
}

func TestBandUsesTheShareOfBooks(t *testing.T) {
	cases := []struct {
		matches int
		want    string
	}{{500, "common"}, {499, "mid"}, {50, "mid"}, {49, "rare"}, {0, "no_match"}}
	for _, testCase := range cases {
		if got := band([]string{"word"}, testCase.matches, 1000); got != testCase.want {
			t.Fatalf("band of %d in 1000 books = %q, want %q", testCase.matches, got, testCase.want)
		}
	}
}

func TestProbeWordsUseTheRarestWordOfEachBook(t *testing.T) {
	index := oracle.NewReferenceIndex()
	index.Add(models.Book{ID: 1, Body: "whale ship"})
	index.Add(models.Book{ID: 2, Body: "whale ship harpoon harpoon"})
	index.Add(models.Book{ID: 3, Body: "whale ship lighthouse harpoon"})
	probes, unprobed, err := probeWords(index, []models.BookID{3, 2})
	if err != nil {
		t.Fatal(err)
	}
	want := []workloadProbe{{BookID: 3, Word: "lighthouse", Books: 1, Postings: 4}, {BookID: 2, Word: "harpoon", Books: 2, Postings: 3}}
	if !reflect.DeepEqual(probes, want) || len(unprobed) != 0 {
		t.Fatalf("probes = %+v and unprobed %v, want %+v and none", probes, unprobed, want)
	}
}

func TestProbeWordsListBooksWithoutAUsableWord(t *testing.T) {
	index := oracle.NewReferenceIndex()
	for id := 1; id <= probeResultsLimit+1; id++ {
		index.Add(models.Book{ID: models.BookID(id), Body: "whale ship"})
	}
	probes, unprobed, err := probeWords(index, []models.BookID{1})
	if err != nil {
		t.Fatal(err)
	}
	if len(probes) != 0 || !reflect.DeepEqual(unprobed, []models.BookID{1}) {
		t.Fatalf("probes = %+v and unprobed %v, want none and [1]", probes, unprobed)
	}
}

func TestSplitBatchesFollowsThePlanInOrder(t *testing.T) {
	books := []models.BookID{1, 2, 3, 4, 5}
	batches, err := splitBatches(books, []batchPlan{{name: "a", size: 2}, {name: "b", size: 3}})
	if err != nil {
		t.Fatal(err)
	}
	want := []workloadBatch{{Name: "a", BookIDs: []models.BookID{1, 2}}, {Name: "b", BookIDs: []models.BookID{3, 4, 5}}}
	if !reflect.DeepEqual(batches, want) {
		t.Fatalf("batches = %+v, want %+v", batches, want)
	}
	if _, err := splitBatches(books, []batchPlan{{name: "a", size: 4}}); err == nil {
		t.Fatal("a plan that leaves a book out was accepted")
	}
}

func TestUpdateBatchPlanCoversTheUpdateSet(t *testing.T) {
	total := 0
	for _, step := range updateBatchPlan {
		total += step.size
	}
	if total != 200 {
		t.Fatalf("the batch plan holds %d books, want the 200 of the update set (DECISIONS.md #28)", total)
	}
}
