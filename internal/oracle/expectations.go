package oracle

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"boogle-engine/internal/models"
)

// Expectations is the expected-results file for one logical index state: the corpus sets and
// books it was computed from, the result limit used, and the expected answer of every query.
type Expectations struct {
	Sets    []string        `json:"sets"`
	Books   []models.BookID `json:"books"`
	Limit   int             `json:"limit"`
	Queries []Answer        `json:"queries"`
}

// ReadQueries reads a query set: one query per line, ignoring blank lines and lines that start
// with #.
func ReadQueries(reader io.Reader) ([]string, error) {
	queries := []string{}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		queries = append(queries, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read queries: %w", err)
	}
	return queries, nil
}

// WriteExpectations writes the expected-results file as indented JSON.
func WriteExpectations(writer io.Writer, expectations Expectations) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(expectations)
}

// ReadExpectations reads an expected-results file written by WriteExpectations.
func ReadExpectations(reader io.Reader) (Expectations, error) {
	expectations := Expectations{}
	if err := json.NewDecoder(reader).Decode(&expectations); err != nil {
		return Expectations{}, fmt.Errorf("read expected results: %w", err)
	}
	if expectations.Limit <= 0 || len(expectations.Queries) == 0 {
		return Expectations{}, fmt.Errorf("read expected results: no queries or no positive limit")
	}
	return expectations, nil
}
