package runreport

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var origin = at("2026-12-04T10:00:00Z")

func second(offset float64) time.Time {
	return origin.Add(time.Duration(offset * float64(time.Second)))
}

func answered(offset float64, milliseconds int) Request {
	return Request{At: second(offset), Duration: time.Duration(milliseconds) * time.Millisecond, Status: 200}
}

func failed(offset float64) Request {
	return Request{At: second(offset), Duration: 60 * time.Second, ErrorCode: timeoutErrorCode}
}

func faultRun() Run {
	block := Block{Settings: map[string]string{"block": "fault", "machine": "pc-1427", "failed": "pc-1424"},
		Times: map[string]time.Time{"second_0": origin}, Exits: map[string]int{}}
	requests := []Request{answered(0.2, 80), answered(0.7, 120), answered(1.5, 90), failed(2.1), failed(3.4), answered(4.2, 300),
		answered(5.0, 85)}
	return Run{ID: "fault-a-f1", Block: block, K6: K6Samples{Requests: requests,
		Clients: []ClientSample{{At: second(-0.5), Clients: 25}}},
		Faults: []Fault{{Machine: "pc-1424", KillStarted: second(1.9), RestoreStarted: second(3.5), Healthy: second(4.0)}},
		Controls: map[string]ControlLog{"batch": {Step: "batch", ReadyChanges: []ReadyChange{
			{At: second(-1), Instances: []string{"a", "b"}}, {At: second(2.6), Instances: []string{"a"}},
			{At: second(4.3), Instances: []string{"a", "b"}}}}},
		Membership: []MembershipChange{{At: second(-5), Backends: []string{"x", "y"}}, {At: second(2.2), Backends: []string{"x"}},
			{At: second(4.1), Backends: []string{"x", "y"}}},
		Offsets: map[string]time.Duration{}}
}

func TestBuildTimelineCountsEverySecondAndCarriesTheLastState(t *testing.T) {
	seconds := BuildTimeline(faultRun())

	if len(seconds) != 6 || seconds[0].Offset != 0 || seconds[5].Offset != 5 {
		t.Fatalf("seconds = %+v, want offsets 0 to 5", seconds)
	}
	if seconds[0].Requests != 2 || seconds[0].Max != 120*time.Millisecond || seconds[2].TimedOut != 1 || seconds[2].Succeeded != 0 {
		t.Fatalf("second 0 = %+v, second 2 = %+v", seconds[0], seconds[2])
	}
	if seconds[1].Ready != 2 || seconds[2].Ready != 1 || seconds[4].Ready != 2 || seconds[2].Routing != 1 || seconds[0].Clients != 25 {
		t.Fatalf("ready %d %d %d, routing %d, clients %d", seconds[1].Ready, seconds[2].Ready, seconds[4].Ready, seconds[2].Routing,
			seconds[0].Clients)
	}
	if strings.Join(seconds[1].Events, ";") != "kill pc-1424" || len(seconds[4].Events) != 3 {
		t.Fatalf("events of second 1 %v, of second 4 %v", seconds[1].Events, seconds[4].Events)
	}
}

func TestGapsFindTheSecondsWithoutService(t *testing.T) {
	periods := gaps(BuildTimeline(faultRun()), isWithoutService)

	if len(periods) != 1 || periods[0] != (period{From: 2, To: 3}) {
		t.Fatalf("periods = %+v, want seconds 2 to 3 without service", periods)
	}
}

func TestWindowsCutAtTheKillTheRestorationAndHealthy(t *testing.T) {
	windows := Windows(faultRun())

	names := []string{}
	for _, window := range windows {
		names = append(names, window.Name)
	}
	if strings.Join(names, ",") != "before the fault,down,recovering,after" || !windows[1].From.Equal(second(1.9)) ||
		!windows[3].From.Equal(second(4.0)) {
		t.Fatalf("windows = %+v", windows)
	}
}

func TestWindowsOfABlockWithoutFaultsStartAtItsFirstSearch(t *testing.T) {
	run := faultRun()
	run.Faults = []Fault{}
	run.K6.Requests = []Request{answered(40, 80), answered(70, 90)}

	windows := Windows(run)

	if len(windows) != 1 || !windows[0].From.Equal(second(40)) || !windows[0].To.Equal(second(70).Add(time.Millisecond)) {
		t.Fatalf("windows = %+v, want one from the first to the last search", windows)
	}
}

func TestPoolChangesTimeTheReactionToTheFault(t *testing.T) {
	run := faultRun()

	ready := poolChanges(readyPoints(run.ReadyChanges()), run.FirstKill(), run.FirstRestore())

	if ready.Before != 2 || ready.Smallest != 1 || !ready.FirstLeft.Equal(second(2.6)) || !ready.AllBack.Equal(second(4.3)) {
		t.Fatalf("ready pool = %+v", ready)
	}
}

func TestAlignClocksMovesTheRecordsOfOtherMachines(t *testing.T) {
	run := faultRun()
	run.GatewayMachine = "pc-1427"
	run.Offsets = map[string]time.Duration{"pc-1424": 200 * time.Millisecond}

	run.AlignClocks()

	if !run.Faults[0].KillStarted.Equal(second(1.7)) || len(run.UnalignedFrom) != 0 || !run.Membership[1].At.Equal(second(2.2)) {
		t.Fatalf("kill at %v, unaligned %v, gateway change at %v", run.Faults[0].KillStarted, run.UnalignedFrom, run.Membership[1].At)
	}
}

func TestWriteSummaryReportsTheFaultSections(t *testing.T) {
	run := faultRun()
	run.Controls["reconcile-after"] = ControlLog{Step: "reconcile-after", Reconciled: map[string]string{"books": "1200",
		"lost": "0", "intact": "1200", "unlisted": "[]"}, Retried: []map[string]string{{"kind": "index", "book_id": "7",
		"owner": "pc-1415"}}}
	output := &bytes.Buffer{}

	if err := WriteSummary(output, run, BuildTimeline(run)); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"| down | 1.900 | 3.500 |", "no service): 2 s in 1 periods: [2, 3]",
		"| First left (s after the kill) | 0.700 | 0.300 |", "Tasks with more than one attempt (reconcile-after): 1.",
		"| index | 7 |"} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("summary lacks %q:\n%s", expected, output.String())
		}
	}
}

func TestWriteSummaryWarnsWhenAFaultRunRetriedNoTask(t *testing.T) {
	warning := "no task was in flight on the failed machines: takeover not observed"
	for _, test := range []struct {
		name       string
		block      string
		reconciled map[string]string
		warns      bool
	}{
		{"fault run without retried tasks", "fault", map[string]string{"books": "20", "retried_tasks": "0"}, true},
		{"fault run with retried tasks", "fault", map[string]string{"books": "20", "retried_tasks": "2"}, false},
		{"fault run whose count is missing", "fault", map[string]string{"books": "20"}, true},
		{"scaling run", "scaling", map[string]string{"books": "20", "retried_tasks": "0"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			run := faultRun()
			run.Block.Settings["block"] = test.block
			run.Controls["reconcile-after"] = ControlLog{Step: "reconcile-after", Reconciled: test.reconciled}
			output := &bytes.Buffer{}

			if err := WriteSummary(output, run, BuildTimeline(run)); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(output.String(), warning) != test.warns {
				t.Fatalf("warning shown %v, want %v:\n%s", !test.warns, test.warns, output.String())
			}
		})
	}
}

func TestWriteTimelineLeavesUnknownCellsEmpty(t *testing.T) {
	output := &bytes.Buffer{}
	seconds := []Second{{Offset: -1, Start: second(-1), Clients: unknown, Ready: unknown, Routing: 2, Retried: unknown,
		StaleAnswers: 1, Events: []string{}}}

	if err := WriteTimeline(output, seconds); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(output.String()), "\n"); lines[1] != "-1,2026-12-04T09:59:59Z,0,0,0,0,,,,,,2,,,1" {
		t.Fatalf("row = %q", lines[1])
	}
}

func TestWriteSummaryWarnsWhenBooksAreStillStaleAfterTheRestoration(t *testing.T) {
	warning := "books are still stale after the restoration"
	for _, test := range []struct {
		name  string
		stale string
		warns bool
	}{
		{"stale books", "3", true},
		{"no stale book", "0", false},
		{"a reconciliation without the class", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			run := faultRun()
			reconciled := map[string]string{"books": "20", "retried_tasks": "1", "duplicated": "0"}
			if test.stale != "" {
				reconciled["stale"] = test.stale
			}
			run.Controls["reconcile-after"] = ControlLog{Step: "reconcile-after", Reconciled: reconciled}
			output := &bytes.Buffer{}

			if err := WriteSummary(output, run, BuildTimeline(run)); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(output.String(), warning) != test.warns || !strings.Contains(output.String(), "| duplicated | 0 |") {
				t.Fatalf("warning shown %v, want %v, or the duplicated row is missing:\n%s", !test.warns, test.warns, output.String())
			}
		})
	}
}
