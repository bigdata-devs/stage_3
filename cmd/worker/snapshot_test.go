package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
)

func writeTestSnapshot(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "index.snapshot")
	snapshot := memindex.Snapshot{
		IndexVersion: 4,
		Books: []models.BookMetadata{
			{BookID: 2701, Title: "Moby Dick", Author: "Herman Melville", Language: "en", PublicationYear: 1851},
			{BookID: 84, Title: "Frankenstein", Author: "Mary Shelley", Language: "en", PublicationYear: 1818},
		},
		Terms: []memindex.TermPostings{
			{Term: "whale", Postings: []memindex.Posting{{BookID: 84, Frequency: 1}, {BookID: 2701, Frequency: 900}}},
		},
	}
	if _, err := memindex.WriteFile(path, snapshot); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

func snapshotWorker(t *testing.T, path string) http.Handler {
	t.Helper()
	config, err := parseConfig([]string{"-roles", "search", "-index-snapshot", path})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	parts, err := mountRoles(config, datamartConnection{})
	if err != nil {
		t.Fatalf("a search role with an index snapshot must start without a datamart, got %v", err)
	}
	return parts.router
}

func get(router http.Handler, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestSearchRoleServesFromAnIndexSnapshotWithoutTheDatamart(t *testing.T) {
	router := snapshotWorker(t, writeTestSnapshot(t))
	cases := []struct {
		target string
		want   string
	}{
		{target: "/search?q=whale", want: `"total":2`},
		{target: "/search?q=whale", want: `"results":[{"book_id":2701`},
		{target: "/books/84", want: `"title":"Frankenstein"`},
		{target: "/search/filters", want: `"years":[1818,1851]`},
		{target: "/health/ready/search", want: "version 4 loaded from"},
	}
	for _, testCase := range cases {
		recorder := get(router, testCase.target)
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), testCase.want) {
			t.Errorf("GET %s = %d %s, want 200 with %s", testCase.target, recorder.Code, recorder.Body.String(), testCase.want)
		}
	}
}

func TestSearchRoleRefusesToStartWithAMissingSnapshot(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "search", "-index-snapshot", filepath.Join(t.TempDir(), "missing.snapshot")})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if _, err := mountRoles(config, datamartConnection{}); err == nil {
		t.Fatal("expected an error for a snapshot file that does not exist")
	}
}

func TestSearchRoleWithoutASnapshotStillNeedsTheDatamart(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "search"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if _, err := mountRoles(config, datamartConnection{}); !errors.Is(err, errNoDatamart) {
		t.Fatalf("mountRoles = %v, want errNoDatamart", err)
	}
}
