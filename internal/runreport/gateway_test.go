package runreport

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

const gatewayLog = `2026-12-05T18:46:49.512Z [GATEWAY] routing membership search_replicas=[192.168.0.14:7010 192.168.0.14:7020]
2026-12-05T18:46:49+00:00 request_id=a1 "GET /search?q=king&limit=10 HTTP/1.1" 200 326 upstream=192.168.0.14:7020 served_by=w2 index_version=3 request_time=0.004 upstream_time=0.004
2026-12-05T18:46:50+00:00 request_id=a2 "GET /search?q=king&offset=0&limit=10&author=Twain HTTP/1.1" 200 326 upstream=192.168.0.14:7010, 192.168.0.14:7020 served_by=w2 index_version=3 request_time=0.008 upstream_time=0.004, 0.004
2026-12-05T18:46:50+00:00 request_id=a3 "GET /search?q=old%20man HTTP/1.1" 200 2415 upstream=192.168.0.14:7040 served_by=w4 index_version=2 request_time=0.010 upstream_time=0.005
2026-12-05T18:46:51+00:00 request_id=a4 "GET /books/1342 HTTP/1.1" 503 90 upstream=192.168.0.14:7010, 192.168.0.14:7040 : - served_by=- index_version=- request_time=1.004 upstream_time=1.000, 0.001 : -
2026-12-05T18:46:51+00:00 request_id=a5 "GET /search?q=sea HTTP/1.1" 200 120 upstream=192.168.0.14:7030 served_by=b-w3 index_version= request_time=0.004 upstream_time=0.004
nginx: [warn] a line that is not a request
`

func TestParseGatewayReadsRetriesAndStaleAnswers(t *testing.T) {
	gateway, err := ParseGateway(strings.NewReader(gatewayLog))

	if err != nil || len(gateway.Membership) != 1 || len(gateway.Answers) != 5 {
		t.Fatalf("gateway = %+v, %v; want one membership change and five answers", gateway, err)
	}
	retried, stale := []string{}, []string{}
	for _, answer := range gateway.Answers {
		if answer.Retried() {
			retried = append(retried, answer.Upstreams[0])
		}
		if answer.Stale {
			stale = append(stale, answer.At.Format("15:04:05"))
		}
	}
	if !slices.Equal(retried, []string{"192.168.0.14:7010", "192.168.0.14:7010"}) || !slices.Equal(stale, []string{"18:46:50"}) {
		t.Fatalf("retried first on %v, stale at %v; want 7010 twice and one stale answer at 18:46:50", retried, stale)
	}
	failed := gateway.Answers[3]
	if failed.Status != 503 || len(failed.Upstreams) != 2 || failed.IndexVersion != 0 || !failed.At.Equal(at("2026-12-05T18:46:51Z")) {
		t.Fatalf("failed answer = %+v", failed)
	}
}

func TestTimelineAndSummaryCountTheGatewayRetriesAndStaleAnswers(t *testing.T) {
	run := faultRun()
	run.GatewayAnswers = []GatewayAnswer{
		{At: second(1), Status: 200, Upstreams: []string{"10.0.0.1:7000"}, IndexVersion: 3},
		{At: second(2), Status: 200, Upstreams: []string{"10.0.0.2:7000", "10.0.0.1:7000"}, IndexVersion: 3},
		{At: second(2), Status: 200, Upstreams: []string{"10.0.0.2:7000", "10.0.0.3:7000"}, IndexVersion: 3},
		{At: second(4), Status: 200, Upstreams: []string{"10.0.0.3:7000"}, IndexVersion: 2, Stale: true},
	}

	seconds := BuildTimeline(run)
	output := &bytes.Buffer{}
	if err := WriteSummary(output, run, seconds); err != nil {
		t.Fatal(err)
	}

	if seconds[2].Retried != 2 || seconds[4].StaleAnswers != 1 || seconds[0].Retried != 0 {
		t.Fatalf("retried in second 2 = %d, stale in second 4 = %d", seconds[2].Retried, seconds[4].StaleAnswers)
	}
	for _, expected := range []string{"| down | 1.900 | 3.500 |", "| 2 | 0 |", "| 0 | 1 |", "| 10.0.0.2:7000 | 2 |",
		"retried on another instance: 1 s in 1 periods: [2, 2]"} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("summary lacks %q:\n%s", expected, output.String())
		}
	}
}

func TestSummarySaysWhenTheRunHasNoGatewayLog(t *testing.T) {
	run := faultRun()
	output := &bytes.Buffer{}

	if err := WriteSummary(output, run, BuildTimeline(run)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "not recorded (no gateway log in this run)") || !strings.Contains(output.String(), "| — | — |") {
		t.Fatalf("summary:\n%s", output.String())
	}
}
