package runreport

import (
	"bufio"
	"io"
	"strings"
)

const concurrencyMarker = "[WORKER] concurrency"

// WorkerThreads is the concurrency a worker reported when it started (statement §2.1, threads
// apart from machines and instances): the machine whose folder held its log, its node and roles,
// its ingestion claim loops (-workers), its indexing concurrency (-max-concurrent-updates), the
// Go runtime's GOMAXPROCS and the CPUs the machine has.
type WorkerThreads struct {
	Machine              string
	Node                 string
	Roles                string
	IngestWorkers        string
	MaxConcurrentUpdates string
	GOMAXPROCS           string
	CPUs                 string
}

// ParseWorkerThreads reads a worker container log and returns every concurrency line it holds,
// one per start of the worker, oldest first.
func ParseWorkerThreads(reader io.Reader) ([]WorkerThreads, error) {
	starts := []WorkerThreads{}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		if !strings.Contains(scanner.Text(), concurrencyMarker) {
			continue
		}
		fields := parseLogfmt(scanner.Text())
		if fields["msg"] != concurrencyMarker {
			continue
		}
		starts = append(starts, WorkerThreads{Node: fields["node"], Roles: fields["roles"], IngestWorkers: fields["ingest_workers"],
			MaxConcurrentUpdates: fields["max_concurrent_updates"], GOMAXPROCS: fields["gomaxprocs"], CPUs: fields["num_cpu"]})
	}
	return starts, scanner.Err()
}

func (report *markdown) threads(run Run) {
	report.line("## Threads per worker (§2.1)")
	report.line("")
	if len(run.Threads) == 0 {
		report.line("Not recorded: no worker log of this run holds a `%s` line.", concurrencyMarker)
		report.line("")
		return
	}
	rows := [][]string{}
	for _, worker := range run.Threads {
		rows = append(rows, []string{worker.Machine, worker.Node, worker.Roles, worker.IngestWorkers, worker.MaxConcurrentUpdates,
			worker.GOMAXPROCS, worker.CPUs})
	}
	report.table([]string{"Machine", "Node", "Roles", "Ingest claim loops (-workers)",
		"Index concurrency (-max-concurrent-updates)", "GOMAXPROCS", "CPUs"}, rows)
	report.line("One process per worker; each search request runs on its own goroutine. Last start of each worker.")
	report.line("")
}
