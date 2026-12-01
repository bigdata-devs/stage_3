package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
)

func TestSearchReadsTheDatamartByDefault(t *testing.T) {
	config, err := parseConfig([]string{})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if config.snapshot.followsPublished() || config.snapshot.maxLag != defaultSnapshotMaxLag {
		t.Fatalf("default snapshot settings = %+v, want the datamart and a lag of %s", config.snapshot, defaultSnapshotMaxLag)
	}
}

func TestSearchIndexFlagChoosesThePublishedSnapshots(t *testing.T) {
	config, err := parseConfig([]string{"-search-index", "snapshots", "-snapshot-max-lag", "3m"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if !config.snapshot.followsPublished() || config.snapshot.maxLag != 3*time.Minute {
		t.Fatalf("snapshot settings = %+v, want the published snapshots with a lag of 3m", config.snapshot)
	}
}

func TestSearchIndexFlagRejectsUnknownAndConflictingSources(t *testing.T) {
	for _, arguments := range [][]string{
		{"-search-index", "hazelcast"},
		{"-search-index", "snapshots", "-index-snapshot", "base.snapshot"},
	} {
		if _, err := parseConfig(arguments); err == nil {
			t.Errorf("parseConfig(%v) accepted the source", arguments)
		}
	}
}

func TestPublishedSnapshotsNeedTheObjectStore(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "search", "-search-index", "snapshots"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if _, err := openSearchSource(config, datamartConnection{}); !errors.Is(err, errSnapshotsNeedObjectStore) {
		t.Fatalf("openSearchSource without an object store = %v, want errSnapshotsNeedObjectStore", err)
	}
}

func TestEveryAnswerNamesTheSnapshotItCameFrom(t *testing.T) {
	live := memindex.NewLive()
	handler := searchSource{versions: live}.announceVersion(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		live.Swap(8, memindex.New(memindex.Snapshot{Books: []models.BookMetadata{}}))
		writer.WriteHeader(http.StatusOK)
	}))

	before := httptest.NewRecorder()
	handler.ServeHTTP(before, httptest.NewRequest(http.MethodGet, "/search?q=whale", nil))
	live.Swap(7, memindex.New(memindex.Snapshot{Books: []models.BookMetadata{}}))
	pinned := httptest.NewRecorder()
	handler.ServeHTTP(pinned, httptest.NewRequest(http.MethodGet, "/search?q=whale", nil))

	if got := before.Header().Get(indexVersionHeader); got != "" {
		t.Errorf("with nothing loaded the answer names version %q, want none", got)
	}
	if got := pinned.Header().Get(indexVersionHeader); got != "7" {
		t.Errorf("the answer names version %q, want 7, the one current when it started", got)
	}
}

func TestTheDatamartSourceNamesNoSnapshot(t *testing.T) {
	recorder := httptest.NewRecorder()
	searchSource{}.announceVersion(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/search?q=whale", nil))
	if got := recorder.Header().Get(indexVersionHeader); got != "" {
		t.Errorf("a datamart answer names snapshot %q, want none", got)
	}
}
