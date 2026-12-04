package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"boogle-engine/internal/bookmirror"
	"boogle-engine/internal/corpus"
	"boogle-engine/internal/crawler"
	"boogle-engine/internal/models"
	"boogle-engine/internal/oracle"
)

const (
	defaultQueriesPath  = "corpus/queries.txt"
	defaultExpectedDir  = "corpus/expected"
	defaultExpectSets   = "smoke"
	defaultResultsLimit = 20
)

type expectConfig struct {
	store       storeConfig
	sets        []corpus.Set
	queriesPath string
	outputPath  string
	limit       int
}

func runExpect(ctx context.Context, arguments []string) error {
	config, err := parseExpectConfig(arguments)
	if err != nil {
		return err
	}
	queries, err := readQueryFile(config.queriesPath)
	if err != nil {
		return err
	}
	books, index, err := buildReferenceIndex(ctx, config.store, config.sets)
	if err != nil {
		return err
	}
	expectations, err := expectAnswers(config, books, index, queries)
	if err != nil {
		return err
	}
	return writeExpectationsFile(config.outputPath, expectations)
}

func parseExpectConfig(arguments []string) (expectConfig, error) {
	config := expectConfig{}
	flags := newStoreFlags("corpus expect", &config.store)
	rawSets := flags.String("set", defaultExpectSets, "comma-separated corpus sets the index holds (smoke, base, update)")
	flags.StringVar(&config.queriesPath, "queries", defaultQueriesPath, "query set, one query per line")
	flags.StringVar(&config.outputPath, "out", "", "expected-results file to write (default corpus/expected/<sets>.json)")
	flags.IntVar(&config.limit, "limit", defaultResultsLimit, "results kept per query, as the limit parameter of GET /search")
	if err := flags.Parse(arguments); err != nil {
		return expectConfig{}, err
	}
	sets, err := parseSets(*rawSets)
	if err != nil {
		return expectConfig{}, err
	}
	if config.limit < 1 || config.limit > 100 {
		return expectConfig{}, fmt.Errorf("-limit must be between 1 and 100, got %d", config.limit)
	}
	config.sets = sets
	if config.outputPath == "" {
		config.outputPath = filepath.Join(defaultExpectedDir, strings.ReplaceAll(*rawSets, ",", "+")+".json")
	}
	return config, nil
}

func parseSets(raw string) ([]corpus.Set, error) {
	known := map[corpus.Set]bool{corpus.SetSmoke: true, corpus.SetBase: true, corpus.SetUpdate: true}
	sets := []corpus.Set{}
	for _, field := range strings.Split(raw, ",") {
		set := corpus.Set(strings.TrimSpace(field))
		if !known[set] {
			return nil, fmt.Errorf("unknown corpus set %q: use smoke, base or update", set)
		}
		sets = append(sets, set)
	}
	return sets, nil
}

func readQueryFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return oracle.ReadQueries(file)
}

func buildReferenceIndex(ctx context.Context, store storeConfig, sets []corpus.Set) ([]models.BookID, *oracle.ReferenceIndex, error) {
	manifest, mirror, err := openStore(store)
	if err != nil {
		return nil, nil, err
	}
	index := oracle.NewReferenceIndex()
	books, err := addSets(ctx, index, manifest, mirror, sets)
	if err != nil {
		return nil, nil, err
	}
	return books, index, nil
}

func addSets(ctx context.Context, index *oracle.ReferenceIndex, manifest corpus.Manifest, mirror bookmirror.Directory,
	sets []corpus.Set) ([]models.BookID, error) {
	books := []models.BookID{}
	wanted := map[corpus.Set]bool{}
	for _, set := range sets {
		wanted[set] = true
	}
	for _, entry := range manifest {
		if !wanted[entry.Set] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		book, err := readVerifiedBook(mirror, entry)
		if err != nil {
			return nil, err
		}
		index.Add(book)
		books = append(books, entry.BookID)
	}
	slog.Info("[CORPUS] reference index built", "sets", sets, "books", index.Books())
	return books, nil
}

func readVerifiedBook(mirror bookmirror.Directory, entry corpus.Entry) (models.Book, error) {
	content, found, err := mirror.Read(entry.BookID)
	if err != nil {
		return models.Book{}, err
	}
	if !found {
		return models.Book{}, fmt.Errorf("book %d is not in the mirror: run corpus fetch first", entry.BookID)
	}
	if corpus.Checksum(content) != entry.SHA256 {
		return models.Book{}, fmt.Errorf("book %d in the mirror differs from the manifest: run corpus verify", entry.BookID)
	}
	return crawler.SplitBookText(entry.BookID, string(content))
}

func expectAnswers(config expectConfig, books []models.BookID, index *oracle.ReferenceIndex, queries []string) (oracle.Expectations, error) {
	expectations := oracle.Expectations{Sets: setNames(config.sets), Books: books, Limit: config.limit, Queries: []oracle.Answer{}}
	for _, query := range queries {
		answer, err := index.Answer(query, config.limit)
		if err != nil {
			return oracle.Expectations{}, err
		}
		expectations.Queries = append(expectations.Queries, answer)
	}
	return expectations, nil
}

func setNames(sets []corpus.Set) []string {
	names := make([]string, 0, len(sets))
	for _, set := range sets {
		names = append(names, string(set))
	}
	return names
}

func writeExpectationsFile(path string, expectations oracle.Expectations) error {
	var buffer bytes.Buffer
	if err := oracle.WriteExpectations(&buffer, expectations); err != nil {
		return err
	}
	slog.Info("[CORPUS] expected results written", "path", path, "queries", len(expectations.Queries),
		"books", len(expectations.Books))
	return writeFile(path, buffer.Bytes())
}
