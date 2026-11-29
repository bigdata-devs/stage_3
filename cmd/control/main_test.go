package main

import (
	"slices"
	"testing"
	"time"

	"boogle-engine/internal/models"
)

func TestParseConfigAcceptsVerifyWithoutBookIDs(t *testing.T) {
	config, err := parseConfig([]string{"-verify", "-search-url", "http://localhost:7003"})

	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if !config.verify || config.searchURL != "http://localhost:7003" || len(config.bookIDs) != 0 {
		t.Fatalf("config = %+v, want verify mode against http://localhost:7003 without candidates", config)
	}
}

func TestParseConfigAcceptsPublishWithoutBookIDs(t *testing.T) {
	config, err := parseConfig([]string{"-publish", "-wait-timeout", "5m"})

	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if !config.publish || config.waitTimeout != 5*time.Minute || len(config.bookIDs) != 0 {
		t.Fatalf("config = %+v, want publish mode waiting 5m without candidates", config)
	}
}

func TestParseConfigAcceptsCheckQueriesWithoutBookIDs(t *testing.T) {
	config, err := parseConfig([]string{"-check-queries", "corpus/expected/smoke.json"})

	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if config.checkQueries != "corpus/expected/smoke.json" || config.searchURL == "" || len(config.bookIDs) != 0 {
		t.Fatalf("config = %+v, want query-check mode with a search URL and no candidates", config)
	}
	if _, err := parseConfig([]string{"-check-queries", "x.json", "-search-url", ""}); err == nil {
		t.Fatal("parseConfig accepted -check-queries without a search URL")
	}
}

func TestParseConfigRejectsVerifyWithoutSearchURL(t *testing.T) {
	if _, err := parseConfig([]string{"-verify", "-search-url", ""}); err == nil {
		t.Fatal("parseConfig accepted -verify without a search URL")
	}
}

func TestParseConfigNeedsSomethingToWaitFor(t *testing.T) {
	if _, err := parseConfig([]string{}); err == nil {
		t.Fatal("parseConfig accepted a run without book IDs, -discover or -retry-failed")
	}
	for _, arguments := range [][]string{{"-discover"}, {"-retry-failed"}} {
		if _, err := parseConfig(arguments); err != nil {
			t.Errorf("parseConfig(%v) = %v, want it accepted", arguments, err)
		}
	}
}

func TestParseConfigJoinsTheListAndTheRange(t *testing.T) {
	config, err := parseConfig([]string{"-ids", "1342,84", "-from", "10", "-to", "11", "-wait-timeout", "5m"})

	if err != nil || !slices.Equal(config.bookIDs, []models.BookID{1342, 84, 10, 11}) || config.waitTimeout != 5*time.Minute {
		t.Fatalf("parseConfig = %+v, %v; want four candidates and a 5m wait", config, err)
	}
}

func TestParseConfigRejectsTheFlagsOfTheOldOrchestrator(t *testing.T) {
	for _, removed := range []string{"-workers", "-state-dir", "-indexing-url", "-attempts"} {
		if _, err := parseConfig([]string{"-ids", "1", removed, "4"}); err == nil {
			t.Errorf("parseConfig accepted %s, which the control module no longer has", removed)
		}
	}
}
