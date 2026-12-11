package runreport

import (
	"encoding/csv"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

const unknown = -1

// Second is one second of the timeline, counted from the block's second 0: the searches that
// ended in it, and at its end the k6 clients, the ready search instances the probe saw and the
// backends of the gateway's routing pool (unknown, -1, before the first record of each; for the
// pool, before the first change or the pool inferred from the gateway's answers), the
// requests the gateway retried on another instance and the stale answers it passed on (unknown
// without a gateway log), plus what happened in it.
type Second struct {
	Offset int
	Start  time.Time
	LoadStats
	Clients      int
	Ready        int
	Routing      int
	Retried      int
	StaleAnswers int
	Events       []string
}

// BuildTimeline cuts the run into seconds, from the first to the last search k6 recorded.
func BuildTimeline(run Run) []Second {
	origin := run.Block.Origin()
	first, last, found := requestSpan(run.K6.Requests, origin)
	if !found {
		return []Second{}
	}
	bySecond := map[int][]Request{}
	for _, request := range run.K6.Requests {
		bySecond[secondOf(request.At, origin)] = append(bySecond[secondOf(request.At, origin)], request)
	}
	readyChanges := run.ReadyChanges()
	seconds := make([]Second, 0, last-first+1)
	for offset := first; offset <= last; offset++ {
		start := origin.Add(time.Duration(offset) * time.Second)
		end := start.Add(time.Second)
		seconds = append(seconds, Second{Offset: offset, Start: start, LoadStats: loadStats(bySecond[offset]),
			Clients: clientsAt(run.K6.Clients, end), Ready: readyAt(readyChanges, end), Routing: routingAt(run.RoutingChanges(), end),
			Retried: unknown, StaleAnswers: unknown, Events: []string{}})
	}
	addGatewayAnswers(seconds, run.GatewayAnswers, origin)
	addEvents(seconds, run.Events(), origin)
	return seconds
}

func addGatewayAnswers(seconds []Second, answers []GatewayAnswer, origin time.Time) {
	if len(seconds) == 0 || len(answers) == 0 {
		return
	}
	for position := range seconds {
		seconds[position].Retried, seconds[position].StaleAnswers = 0, 0
	}
	for _, answer := range answers {
		position := secondOf(answer.At, origin) - seconds[0].Offset
		if position < 0 || position >= len(seconds) {
			continue
		}
		if answer.Retried() {
			seconds[position].Retried++
		}
		if answer.Stale {
			seconds[position].StaleAnswers++
		}
	}
}

func secondOf(moment time.Time, origin time.Time) int {
	return int(math.Floor(moment.Sub(origin).Seconds()))
}

func requestSpan(requests []Request, origin time.Time) (int, int, bool) {
	if len(requests) == 0 {
		return 0, 0, false
	}
	first, last := secondOf(requests[0].At, origin), secondOf(requests[0].At, origin)
	for _, request := range requests {
		first, last = min(first, secondOf(request.At, origin)), max(last, secondOf(request.At, origin))
	}
	return first, last, true
}

func clientsAt(samples []ClientSample, end time.Time) int {
	clients := unknown
	for _, sample := range samples {
		if sample.At.Before(end) {
			clients = sample.Clients
		}
	}
	return clients
}

func readyAt(changes []ReadyChange, end time.Time) int {
	ready := unknown
	for _, change := range changes {
		if change.At.Before(end) {
			ready = len(change.Instances)
		}
	}
	return ready
}

func routingAt(changes []MembershipChange, end time.Time) int {
	routing := unknown
	for _, change := range changes {
		if change.At.Before(end) {
			routing = len(change.Backends)
		}
	}
	return routing
}

func addEvents(seconds []Second, events []Event, origin time.Time) {
	if len(seconds) == 0 {
		return
	}
	for _, event := range events {
		position := secondOf(event.At, origin) - seconds[0].Offset
		if position >= 0 && position < len(seconds) {
			seconds[position].Events = append(seconds[position].Events, event.Name)
		}
	}
}

// WriteTimeline writes the seconds as CSV, one row per second; unknown counts and the times of a
// second with no answered search are left empty.
func WriteTimeline(writer io.Writer, seconds []Second) error {
	rows := csv.NewWriter(writer)
	header := []string{"second", "utc", "requests", "succeeded", "failed", "timed_out", "p50_ms", "p95_ms", "max_ms",
		"clients", "ready_instances", "routing_backends", "events", "gateway_retried", "stale_answers"}
	if err := rows.Write(header); err != nil {
		return err
	}
	for _, second := range seconds {
		if err := rows.Write(timelineRow(second)); err != nil {
			return err
		}
	}
	rows.Flush()
	return rows.Error()
}

func timelineRow(second Second) []string {
	return []string{strconv.Itoa(second.Offset), second.Start.Format("2006-01-02T15:04:05Z"), strconv.Itoa(second.Requests),
		strconv.Itoa(second.Succeeded), strconv.Itoa(second.Failed), strconv.Itoa(second.TimedOut),
		latencyCell(second, second.Median), latencyCell(second, second.P95), latencyCell(second, second.Max),
		countCell(second.Clients), countCell(second.Ready), countCell(second.Routing), strings.Join(second.Events, "; "),
		countCell(second.Retried), countCell(second.StaleAnswers)}
}

func latencyCell(second Second, duration time.Duration) string {
	if second.Succeeded == 0 {
		return ""
	}
	return strconv.FormatFloat(milliseconds(duration), 'f', 1, 64)
}

func countCell(count int) string {
	if count == unknown {
		return ""
	}
	return strconv.Itoa(count)
}
