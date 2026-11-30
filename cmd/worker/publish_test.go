package main

import (
	"errors"
	"testing"
	"time"

	"boogle-engine/internal/mongodb"
)

func TestAutomaticPublicationIsOffByDefault(t *testing.T) {
	config, err := parseConfig([]string{})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if config.publishing.automatic() || config.publishing.maxWait != defaultPublishMaxWait {
		t.Fatalf("default publishing = %+v, want off with a maximum wait of %s", config.publishing, defaultPublishMaxWait)
	}
}

func TestPublishingFlagsTurnTheRuleOn(t *testing.T) {
	config, err := parseConfig([]string{"-publish-quiet", "10s", "-publish-max-wait", "90s"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if !config.publishing.automatic() || config.publishing.quiet != 10*time.Second || config.publishing.maxWait != 90*time.Second {
		t.Fatalf("publishing = %+v, want on with 10s and 90s", config.publishing)
	}
}

func TestPublishingFlagsRejectImpossibleTimes(t *testing.T) {
	for _, arguments := range [][]string{{"-publish-quiet", "-1s"}, {"-publish-max-wait", "0s"}} {
		if _, err := parseConfig(arguments); err == nil {
			t.Errorf("parseConfig(%v) accepted the times", arguments)
		}
	}
}

func TestAutomaticPublicationNeedsTheObjectStore(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "indexing", "-publish-quiet", "10s"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	parts := &workerParts{loops: []backgroundLoop{}}
	if err := mountPublishing(parts, config, openedLake{}, mongodb.Client{}); !errors.Is(err, errPublishNeedsObjectStore) {
		t.Fatalf("mountPublishing without an object store = %v, want errPublishNeedsObjectStore", err)
	}
}

func TestWithoutTheObjectStoreNothingIsPublished(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "indexing"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	parts := &workerParts{loops: []backgroundLoop{}}
	if err := mountPublishing(parts, config, openedLake{}, mongodb.Client{}); err != nil || len(parts.loops) != 0 {
		t.Fatalf("mountPublishing without an object store = %d loops, %v; want none and no error", len(parts.loops), err)
	}
}
