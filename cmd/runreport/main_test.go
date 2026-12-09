package main

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeGzip(t *testing.T, path string, content string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zipped := gzip.NewWriter(file)
	if _, err := zipped.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := zipped.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func collectedRun(t *testing.T) string {
	t.Helper()
	run := filepath.Join(t.TempDir(), "lab-2026-12-09-fault-a-f1")
	driver := filepath.Join(run, "pc-1427")
	writeTestFile(t, filepath.Join(driver, "block.txt"), "run lab-2026-12-09-fault-a-f1\nblock fault\nmachine pc-1427\nbatch fault-1\n"+
		"failed pc-1424\nsecond_0 2026-12-09T12:00:00.000Z\ncontrol_batch_started_at 2026-12-09T12:00:00.100Z\n")
	writeTestFile(t, filepath.Join(driver, "control-batch.txt"),
		`time=2026-12-09T11:59:59.000Z level=INFO msg="[CONTROL] ready search instances" instances="[a b]"`+"\n"+
			`time=2026-12-09T12:00:03.000Z level=INFO msg="[CONTROL] ready search instances" instances=[a]`+"\n")
	writeTestFile(t, filepath.Join(driver, "control-20261209T120000Z.txt"), "an output saved by node.sh control\n")
	writeTestFile(t, filepath.Join(driver, "boogle-pc-1427-nginx-1.txt"),
		"2026-12-09T11:50:00.000Z [GATEWAY] routing membership search_replicas=[x y]\n")
	writeGzip(t, filepath.Join(driver, "k6-fault-raw.csv.gz"), "metric_name,timestamp,metric_value,group,name,status,error_code\n"+
		"http_req_duration,1796817600500,80,,GET /search,200,\nhttp_req_duration,1796817602500,90,,GET /search,200,\n")
	writeTestFile(t, filepath.Join(run, "pc-1424", "fault-pc-1424.txt"), "machine pc-1424\nkill_started_at 2026-12-09T12:00:02.050Z\n")
	writeTestFile(t, filepath.Join(run, "pc-1424", "boogle-pc-1424-worker-1.txt"),
		`time=2026-12-09T11:40:00.000Z level=INFO msg="[WORKER] concurrency" node=pc-1424 roles=ingestion,indexing,search `+
			"ingest_workers=8 max_concurrent_updates=8 gomaxprocs=12 num_cpu=12\n")
	writeTestFile(t, filepath.Join(run, "clocks.txt"), "pc-1424 50\n")
	return run
}

func TestReportWritesTheTimelineAndSummaryOfACollectedRun(t *testing.T) {
	run := collectedRun(t)

	if err := report(run); err != nil {
		t.Fatalf("report: %v", err)
	}

	timeline, err := os.ReadFile(filepath.Join(run, "timeline.csv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(timeline)), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[3], "2,") || !strings.Contains(lines[3], "kill pc-1424") {
		t.Fatalf("timeline = %q, want seconds 0 to 2 with the kill, aligned to 12:00:02.000, in second 2", lines)
	}
	summary, err := os.ReadFile(filepath.Join(run, "summary.md"))
	if err != nil || !strings.Contains(string(summary), "| Failed machines | pc-1424 |") ||
		!strings.Contains(string(summary), "records of other machines aligned with clocks.txt") ||
		!strings.Contains(string(summary), "| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 12 | 12 |") {
		t.Fatalf("summary = %s, %v", summary, err)
	}
}

func TestReportNeedsExactlyOneBlock(t *testing.T) {
	run := collectedRun(t)
	writeTestFile(t, filepath.Join(run, "pc-1415", "block.txt"), "block scaling\n")

	if err := report(run); err == nil {
		t.Fatal("a run folder with two blocks was accepted")
	}
}

func TestReportAddsScalingLevelsAndResourcesWhenTheRunHasThem(t *testing.T) {
	run := collectedRun(t)
	driver := filepath.Join(run, "pc-1427")
	writeTestFile(t, filepath.Join(driver, "k6-levels-1.json"), `{"profile":{"ramp_duration":"1s","hold_duration":"2s","p95_slo_ms":500},`+
		`"levels":[{"vus":25,"requests":500,"throughput_rps":250,"avg_ms":100,"p95_ms":180,"max_ms":300,"error_rate":0}],`+
		`"k6":{"setup_data":{"startedAt":"2026-12-09T12:00:00.000Z"}}}`)
	writeTestFile(t, filepath.Join(run, "pc-1424", "samples.csv"), "time,machine,scope,name,cpu_cores,mem_mb,net_rx_mb,net_tx_mb\n"+
		"2026-12-09T12:00:01.500Z,pc-1424,host,pc-1424,1.5,900,10,10\n2026-12-09T12:00:02.500Z,pc-1424,host,pc-1424,2.5,1100,12,12\n")

	if err := report(run); err != nil {
		t.Fatalf("report: %v", err)
	}

	summary, err := os.ReadFile(filepath.Join(run, "summary.md"))
	if err != nil || !strings.Contains(string(summary), "| 25 | 1 | 250.0 | 100.0 | 180.0 | 300.0 | 0.00 | 1.00 | yes |") ||
		!strings.Contains(string(summary), "**Cost per capacity:** 8.00 CPU cores") {
		t.Fatalf("summary = %s, %v", summary, err)
	}
	resources, err := os.ReadFile(filepath.Join(run, "resources.csv"))
	if err != nil || !strings.Contains(string(resources), `"levels-1, 25 clients",pc-1424,host,pc-1424,2,2.000,1000.0,4.000`) {
		t.Fatalf("resources = %s, %v", resources, err)
	}
}

func TestReportReadsCompressedContainerLogsAndSkipsTheirPlainCopies(t *testing.T) {
	run := collectedRun(t)
	worker := filepath.Join(run, "pc-1424", "boogle-pc-1424-worker-1.txt")
	content, err := os.ReadFile(worker)
	if err != nil {
		t.Fatal(err)
	}
	writeGzip(t, worker+".gz", string(content))
	gateway := filepath.Join(run, "pc-1427", "boogle-pc-1427-nginx-1.txt")
	writeGzip(t, gateway+".gz", "2026-12-09T11:50:00.000Z [GATEWAY] routing membership search_replicas=[x y]\n")
	if err := os.Remove(gateway); err != nil {
		t.Fatal(err)
	}

	if err := report(run); err != nil {
		t.Fatalf("report: %v", err)
	}

	summary, err := os.ReadFile(filepath.Join(run, "summary.md"))
	row := "| pc-1424 | pc-1424 | ingestion,indexing,search | 8 | 8 | 12 | 12 |"
	if err != nil || strings.Count(string(summary), row) != 1 {
		t.Fatalf("summary = %s, %v; want the worker's threads once, from the compressed log", summary, err)
	}
}

func TestContainerLogsPrefersTheCompressedCopyOfALog(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"boogle-a-worker-1.txt", "boogle-a-worker-1.txt.gz", "boogle-b-worker-1.txt", "boogle-c-worker-1.txt.gz"} {
		writeTestFile(t, filepath.Join(folder, name), "")
	}

	got := containerLogs(folder, "*worker*")

	want := []string{"boogle-a-worker-1.txt.gz", "boogle-b-worker-1.txt", "boogle-c-worker-1.txt.gz"}
	if len(got) != len(want) {
		t.Fatalf("containerLogs = %v, want %v", got, want)
	}
	for index, path := range got {
		if filepath.Base(path) != want[index] {
			t.Fatalf("containerLogs = %v, want %v", got, want)
		}
	}
}
