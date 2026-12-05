package main

import (
	"fmt"
	"runtime"
	"testing"
)

func TestConcurrencyAttributesNameTheThreadCountsOfTheWorker(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "ingestion,indexing", "-workers", "5", "-max-concurrent-updates", "3"})
	if err != nil {
		t.Fatal(err)
	}

	got := fmt.Sprint(concurrencyAttributes(config))

	want := fmt.Sprint([]any{"ingest_workers", 5, "max_concurrent_updates", 3, "gomaxprocs", runtime.GOMAXPROCS(0),
		"num_cpu", runtime.NumCPU()})
	if got != want {
		t.Fatalf("attributes = %s, want %s", got, want)
	}
}
