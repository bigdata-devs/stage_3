package runreport

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseWorkerThreadsKeepsEveryStartOfTheWorker(t *testing.T) {
	log := strings.Join([]string{
		`time=2026-12-09T11:40:00.000Z level=INFO msg="[WORKER] concurrency" node=pc-1415 roles=ingestion,indexing,search ` +
			`ingest_workers=8 max_concurrent_updates=8 gomaxprocs=12 num_cpu=12`,
		`time=2026-12-09T11:40:01.000Z level=INFO msg="[WORKER] datamart connected" node=pc-1415`,
		`time=2026-12-09T11:50:00.000Z level=INFO msg="[WORKER] concurrency" node=pc-1415 roles=search ` +
			`ingest_workers=8 max_concurrent_updates=4 gomaxprocs=6 num_cpu=12`,
	}, "\n")

	starts, err := ParseWorkerThreads(strings.NewReader(log))

	if err != nil || len(starts) != 2 {
		t.Fatalf("starts = %+v, %v; want two", starts, err)
	}
	want := WorkerThreads{Node: "pc-1415", Roles: "search", IngestWorkers: "8", MaxConcurrentUpdates: "4", GOMAXPROCS: "6", CPUs: "12"}
	if starts[1] != want {
		t.Fatalf("last start = %+v, want %+v", starts[1], want)
	}
}

func TestWriteSummaryListsTheThreadsOfEveryWorker(t *testing.T) {
	for _, test := range []struct {
		name     string
		threads  []WorkerThreads
		expected string
	}{
		{"recorded", []WorkerThreads{{Machine: "pc-1415", Node: "pc-1415", Roles: "search", IngestWorkers: "8",
			MaxConcurrentUpdates: "8", GOMAXPROCS: "12", CPUs: "12"}}, "| pc-1415 | pc-1415 | search | 8 | 8 | 12 | 12 |"},
		{"not recorded", []WorkerThreads{}, "Not recorded: no worker log of this run"},
	} {
		t.Run(test.name, func(t *testing.T) {
			run := faultRun()
			run.Threads = test.threads
			output := &bytes.Buffer{}

			if err := WriteSummary(output, run, BuildTimeline(run)); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "## Threads per worker (§2.1)") || !strings.Contains(output.String(), test.expected) {
				t.Fatalf("summary lacks %q:\n%s", test.expected, output.String())
			}
		})
	}
}
