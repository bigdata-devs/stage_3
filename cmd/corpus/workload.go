package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"boogle-engine/internal/corpus"
	"boogle-engine/internal/models"
	"boogle-engine/internal/oracle"
)

const (
	defaultVocabularyPath = "corpus/search_vocabulary.txt"
	defaultWorkloadPath   = "corpus/workload.json"
	defaultWorkloadSets   = "smoke,base"
	defaultSplitTerm      = "lentement"
	commonMinShare        = 0.5
	rareMaxShare          = 0.05
	phraseProbability     = 0.2
	probeResultsLimit     = 100
)

var updateBatchPlan = []batchPlan{
	{name: "scaling-1", size: 35}, {name: "scaling-2", size: 35}, {name: "scaling-3", size: 35},
	{name: "scaling-4", size: 35}, {name: "fault-1", size: 20}, {name: "fault-2", size: 20}, {name: "fault-3", size: 20},
}

type batchPlan struct {
	name string
	size int
}

type workloadConfig struct {
	store          storeConfig
	sets           []corpus.Set
	vocabularyPath string
	outputPath     string
	splitTerm      string
}

type vocabularyEntry struct {
	query  string
	weight int
}

type workloadQuery struct {
	Query  string   `json:"query"`
	Weight int      `json:"weight"`
	Kind   string   `json:"kind"`
	Terms  []string `json:"terms"`
	Books  int      `json:"books"`
	Band   string   `json:"band"`
	Shard  string   `json:"shard"`
}

type workloadProbe struct {
	BookID   models.BookID `json:"book_id"`
	Word     string        `json:"word"`
	Books    int           `json:"books"`
	Postings int           `json:"postings"`
}

type workloadBatch struct {
	Name    string          `json:"name"`
	BookIDs []models.BookID `json:"book_ids"`
}

type workload struct {
	Sets              []string         `json:"sets"`
	Books             int              `json:"books"`
	SplitTerm         string           `json:"split_term"`
	CommonMinShare    float64          `json:"common_min_share"`
	RareMaxShare      float64          `json:"rare_max_share"`
	PhraseProbability float64          `json:"phrase_probability"`
	ProbeLimit        int              `json:"probe_limit"`
	Queries           []workloadQuery  `json:"queries"`
	Probes            []workloadProbe  `json:"probes"`
	Unprobed          []models.BookID  `json:"unprobed"`
	Batches           []workloadBatch  `json:"batches"`
	Digests           []workloadDigest `json:"digests"`
}

type workloadDigest struct {
	BookID models.BookID `json:"book_id"`
	models.BookDigest
}

func runWorkload(ctx context.Context, arguments []string) error {
	config, err := parseWorkloadConfig(arguments)
	if err != nil {
		return err
	}
	vocabulary, err := readVocabularyFile(config.vocabularyPath)
	if err != nil {
		return err
	}
	result, err := buildWorkload(ctx, config, vocabulary)
	if err != nil {
		return err
	}
	return writeWorkloadFile(config.outputPath, result)
}

func parseWorkloadConfig(arguments []string) (workloadConfig, error) {
	config := workloadConfig{}
	flags := newStoreFlags("corpus workload", &config.store)
	rawSets := flags.String("set", defaultWorkloadSets, "comma-separated corpus sets loaded before searching (smoke, base)")
	flags.StringVar(&config.vocabularyPath, "vocabulary", defaultVocabularyPath, "search vocabulary, one weighted query per line")
	flags.StringVar(&config.outputPath, "out", defaultWorkloadPath, "workload file to write")
	flags.StringVar(&config.splitTerm, "split-term", defaultSplitTerm,
		"term that splits the postings between the two shards of Design B (MONGO_POSTINGS_SPLIT_TERM)")
	if err := flags.Parse(arguments); err != nil {
		return workloadConfig{}, err
	}
	sets, err := parseSets(*rawSets)
	if err != nil {
		return workloadConfig{}, err
	}
	for _, set := range sets {
		if set == corpus.SetUpdate {
			return workloadConfig{}, errors.New("-set must not hold the update set: its books are the probes and the batches")
		}
	}
	config.sets = sets
	return config, nil
}

func buildWorkload(ctx context.Context, config workloadConfig, vocabulary []vocabularyEntry) (workload, error) {
	manifest, mirror, err := openStore(config.store)
	if err != nil {
		return workload{}, err
	}
	index := oracle.NewReferenceIndex()
	digests := []workloadDigest{}
	addBook := func(book models.Book) {
		index.Add(book)
		digests = append(digests, workloadDigest{BookID: book.ID, BookDigest: models.DigestOf(book)})
	}
	books, err := addSets(ctx, manifest, mirror, config.sets, addBook)
	if err != nil {
		return workload{}, err
	}
	queries, err := measureQueries(index, len(books), vocabulary, config.splitTerm)
	if err != nil {
		return workload{}, err
	}
	updateBooks, err := addSets(ctx, manifest, mirror, []corpus.Set{corpus.SetUpdate}, addBook)
	if err != nil {
		return workload{}, err
	}
	probes, unprobed, err := probeWords(index, updateBooks)
	if err != nil {
		return workload{}, err
	}
	if len(unprobed) > 0 {
		slog.Warn("[CORPUS] update books without a probe word", "books", unprobed,
			"reason", "every indexed word of theirs is held by more than the probe limit of books")
	}
	batches, err := splitBatches(updateBooks, updateBatchPlan)
	if err != nil {
		return workload{}, err
	}
	return workload{Sets: setNames(config.sets), Books: len(books), SplitTerm: config.splitTerm,
		CommonMinShare: commonMinShare, RareMaxShare: rareMaxShare, PhraseProbability: phraseProbability,
		ProbeLimit: probeResultsLimit, Queries: queries, Probes: probes, Unprobed: unprobed, Batches: batches,
		Digests: digests}, nil
}

func readVocabularyFile(path string) ([]vocabularyEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return readVocabulary(file)
}

func readVocabulary(reader io.Reader) ([]vocabularyEntry, error) {
	entries := []vocabularyEntry{}
	scanner := bufio.NewScanner(reader)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entry, err := parseVocabularyLine(line)
		if err != nil {
			return nil, fmt.Errorf("vocabulary line %d: %w", lineNumber, err)
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("the vocabulary holds no query")
	}
	return entries, nil
}

func parseVocabularyLine(line string) (vocabularyEntry, error) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return vocabularyEntry{}, fmt.Errorf("%q is not a weight followed by a query", line)
	}
	weight, err := strconv.Atoi(fields[0])
	if err != nil || weight < 1 {
		return vocabularyEntry{}, fmt.Errorf("%q does not start with a positive weight", line)
	}
	return vocabularyEntry{query: strings.Join(fields[1:], " "), weight: weight}, nil
}

func measureQueries(index *oracle.ReferenceIndex, books int, vocabulary []vocabularyEntry, splitTerm string) ([]workloadQuery, error) {
	queries := make([]workloadQuery, 0, len(vocabulary))
	for _, entry := range vocabulary {
		answer, err := index.Answer(entry.query, 1)
		if err != nil {
			return nil, err
		}
		queries = append(queries, workloadQuery{Query: entry.query, Weight: entry.weight, Kind: queryKind(entry.query),
			Terms: answer.Terms, Books: answer.Total, Band: band(answer.Terms, answer.Total, books),
			Shard: shardOf(answer.Terms, splitTerm)})
	}
	return queries, nil
}

func queryKind(query string) string {
	if len(strings.Fields(query)) > 1 {
		return "phrase"
	}
	return "word"
}

func band(terms []string, matches int, books int) string {
	if len(terms) == 0 {
		return "stop_word"
	}
	if matches == 0 {
		return "no_match"
	}
	share := float64(matches) / float64(books)
	if share >= commonMinShare {
		return "common"
	}
	if share >= rareMaxShare {
		return "mid"
	}
	return "rare"
}

func shardOf(terms []string, splitTerm string) string {
	lower, upper := 0, 0
	for _, term := range terms {
		if term < splitTerm {
			lower++
		} else {
			upper++
		}
	}
	switch {
	case lower > 0 && upper > 0:
		return "both"
	case lower > 0:
		return "lower"
	case upper > 0:
		return "upper"
	}
	return "none"
}

func probeWords(index *oracle.ReferenceIndex, bookIDs []models.BookID) ([]workloadProbe, []models.BookID, error) {
	terms := index.ProbeTerms(bookIDs, probeResultsLimit)
	postings := index.PostingCounts(bookIDs)
	probes := make([]workloadProbe, 0, len(bookIDs))
	unprobed := []models.BookID{}
	for _, bookID := range bookIDs {
		term, found := terms[bookID]
		if !found {
			unprobed = append(unprobed, bookID)
			continue
		}
		answer, err := index.Answer(term.Term, probeResultsLimit)
		if err != nil {
			return nil, nil, err
		}
		if !holdsBook(answer, bookID) {
			return nil, nil, fmt.Errorf("searching %q with limit %d does not return book %d", term.Term, probeResultsLimit, bookID)
		}
		probes = append(probes, workloadProbe{BookID: bookID, Word: term.Term, Books: term.Books, Postings: postings[bookID]})
	}
	return probes, unprobed, nil
}

func holdsBook(answer oracle.Answer, bookID models.BookID) bool {
	for _, hit := range answer.Results {
		if hit.BookID == bookID {
			return true
		}
	}
	return false
}

func splitBatches(bookIDs []models.BookID, plan []batchPlan) ([]workloadBatch, error) {
	planned := 0
	for _, step := range plan {
		planned += step.size
	}
	if planned != len(bookIDs) {
		return nil, fmt.Errorf("the batches hold %d books but the update set has %d", planned, len(bookIDs))
	}
	batches := make([]workloadBatch, 0, len(plan))
	start := 0
	for _, step := range plan {
		batches = append(batches, workloadBatch{Name: step.name, BookIDs: bookIDs[start : start+step.size]})
		start += step.size
	}
	return batches, nil
}

func writeWorkloadFile(path string, result workload) error {
	content, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	slog.Info("[CORPUS] workload written", "path", path, "books", result.Books, "queries", len(result.Queries),
		"probes", len(result.Probes), "batches", len(result.Batches))
	return writeFile(path, append(content, '\n'))
}
