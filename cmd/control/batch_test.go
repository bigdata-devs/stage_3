package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"boogle-engine/internal/consul"
	"boogle-engine/internal/control"
	"boogle-engine/internal/models"
)

func TestParseConfigAcceptsABatchWithAConsulAgent(t *testing.T) {
	config, err := parseConfig([]string{"-batch", "scaling-1", "-consul", "http://consul:8500", "-workload", "w.json"})

	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if config.batch != "scaling-1" || config.consulURL != "http://consul:8500" || config.workloadPath != "w.json" || len(config.bookIDs) != 0 {
		t.Fatalf("config = %+v, want batch scaling-1 of w.json probed through http://consul:8500", config)
	}
}

func TestParseConfigRejectsABatchWithoutConsul(t *testing.T) {
	t.Setenv("CONSUL_URL", "")
	if _, err := parseConfig([]string{"-batch", "scaling-1"}); err == nil {
		t.Fatal("a batch without a Consul agent was accepted")
	}
}

func TestParseConfigKeepsTheHoldOfABatchShorterThanTheWait(t *testing.T) {
	config, err := parseConfig([]string{"-batch", "fault-1", "-consul", "http://consul:8500", "-hold", "8m"})
	if err != nil || config.hold != 8*time.Minute {
		t.Fatalf("parseConfig = %+v, %v; want a hold of 8m", config, err)
	}
	if _, err := parseConfig([]string{"-batch", "fault-1", "-consul", "http://consul:8500", "-hold", "8m", "-wait-timeout", "5m"}); err == nil {
		t.Fatal("a hold longer than the wait timeout was accepted")
	}
}

func TestParseConfigReadsTheSubmissionMomentOfABatch(t *testing.T) {
	config, err := parseConfig([]string{"-batch", "fault-1", "-consul", "http://consul:8500", "-submit-at", "2026-12-10T09:01:59.000Z"})
	if err != nil || !config.submitTime.Equal(time.Date(2026, 12, 10, 9, 1, 59, 0, time.UTC)) {
		t.Fatalf("parseConfig = %+v, %v; want the batch submitted at 09:01:59 UTC", config, err)
	}
	if _, err := parseConfig([]string{"-batch", "fault-1", "-consul", "http://consul:8500", "-submit-at", "09:01:59"}); err == nil {
		t.Fatal("a submission moment without a date was accepted")
	}
}

func TestReadBatchTakesTheBooksAndProbeWordsOfTheCommittedWorkload(t *testing.T) {
	plan, err := readBatch("../../corpus/workload.json", "scaling-1")

	if err != nil {
		t.Fatalf("readBatch: %v", err)
	}
	if len(plan.books) != 35 || plan.resultLimit != 100 {
		t.Fatalf("batch scaling-1 holds %d books with limit %d, want 35 and 100 (DECISIONS.md #28)", len(plan.books), plan.resultLimit)
	}
	for _, book := range plan.books {
		if book.Word == "" || book.Postings < 1 {
			t.Fatalf("book %+v has no probe word or postings", book)
		}
	}
	if _, err := readBatch("../../corpus/workload.json", "scaling-9"); err == nil {
		t.Fatal("an unknown batch was accepted")
	}
}

func TestBatchRefusesABookWithoutAProbeWord(t *testing.T) {
	workload := workloadFile{ProbeLimit: 100}
	workload.Batches = append(workload.Batches, struct {
		Name    string          `json:"name"`
		BookIDs []models.BookID `json:"book_ids"`
	}{Name: "fault-1", BookIDs: []models.BookID{42}})

	if _, err := workload.batch("fault-1"); err == nil {
		t.Fatal("a book without a probe word was accepted")
	}
}

func TestConsulSearchInstancesBuildTheBaseURLOfEachInstance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		fmt.Fprint(writer, `[{"Node":{"Node":"pc-1415"},"Service":{"ID":"boogle-search-pc-1415","Address":"10.0.0.15","Port":7000,"Meta":{"node":"pc-1415"}}}]`)
	}))
	t.Cleanup(server.Close)
	agent, err := consul.NewAgent(server.URL, "")
	if err != nil {
		t.Fatal(err)
	}

	instances, err := consulSearchInstances{agent: agent}.ReadySearchInstances(context.Background())

	want := []control.SearchInstance{{ID: "boogle-search-pc-1415", Node: "pc-1415", BaseURL: "http://10.0.0.15:7000"}}
	if err != nil || !reflect.DeepEqual(instances, want) {
		t.Fatalf("instances = %+v, %v; want %+v", instances, err, want)
	}
}

func TestParseConfigAcceptsAReconciliationWithItsThreeServices(t *testing.T) {
	config, err := parseConfig([]string{"-reconcile", "-consul", "http://consul:8500", "-object-store", "http://garage:3900",
		"-search-url", "http://nginx:7003"})

	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if !config.reconcile || config.objectStoreURL != "http://garage:3900" || len(config.bookIDs) != 0 {
		t.Fatalf("config = %+v, want a reconciliation against http://garage:3900", config)
	}
}

func TestParseConfigRejectsAReconciliationWithoutTheObjectStore(t *testing.T) {
	t.Setenv("OBJECT_STORE_URL", "")
	if _, err := parseConfig([]string{"-reconcile", "-consul", "http://consul:8500"}); err == nil {
		t.Fatal("a reconciliation without the object store was accepted")
	}
}

func TestWorkloadExpectationsCoverEveryCorpusBook(t *testing.T) {
	workload, err := readWorkload("../../corpus/workload.json")
	if err != nil {
		t.Fatalf("readWorkload: %v", err)
	}

	expected := workload.expectations()

	if len(expected.Digests) != 1220 || len(expected.Probes) != 200 {
		t.Fatalf("%d digests and %d probes, want the 1220 books of the corpus and the 200 of the update set",
			len(expected.Digests), len(expected.Probes))
	}
}
