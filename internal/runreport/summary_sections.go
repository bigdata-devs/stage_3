package runreport

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"
)

func (report *markdown) availability(run Run, seconds []Second) {
	rows := [][]string{}
	for _, window := range Windows(run) {
		stats := loadStats(requestsBetween(run.K6.Requests, window.From, window.To))
		length := window.To.Sub(window.From).Seconds()
		rows = append(rows, append([]string{window.Name, run.relative(window.From), run.relative(window.To), fixed(length, 1),
			fixed(float64(stats.Succeeded)/max(length, 0.001), 1), strconv.Itoa(stats.Requests), strconv.Itoa(stats.Failed),
			strconv.Itoa(stats.TimedOut), fixed(100*stats.ErrorRate(), 2), latency(stats, stats.Median),
			latency(stats, stats.P95), latency(stats, stats.Max)}, gatewayCells(run, window)...))
	}
	report.line("## Availability (§5.2)")
	report.line("")
	report.table([]string{"Window", "From (s)", "To (s)", "Length (s)", "Answered/s", "Searches", "Failed", "Timed out",
		"Error %", "p50 ms", "p95 ms", "max ms", "Retried by the gateway", "Stale answers"}, rows)
	report.periods("Seconds with no answered search, while k6 had clients (no service)", gaps(seconds, isWithoutService))
	report.periods("Seconds with at least one failed search", gaps(seconds, hasFailures))
	report.gatewayRetries(run, seconds)
}

func gatewayCells(run Run, window Window) []string {
	if len(run.GatewayAnswers) == 0 {
		return []string{"—", "—"}
	}
	retried, stale := 0, 0
	for _, answer := range run.GatewayAnswers {
		if answer.At.Before(window.From.Truncate(time.Second)) || !answer.At.Before(window.To) {
			continue
		}
		if answer.Retried() {
			retried++
		}
		if answer.Stale {
			stale++
		}
	}
	return []string{strconv.Itoa(retried), strconv.Itoa(stale)}
}

func (report *markdown) gatewayRetries(run Run, seconds []Second) {
	if len(run.GatewayAnswers) == 0 {
		report.line("- Gateway retries and stale answers: not recorded (no gateway log in this run).")
		report.line("")
		return
	}
	report.periods("Seconds with a search the gateway retried on another instance", gaps(seconds, hasRetries))
	report.periods("Seconds with a stale answer (an older snapshot than one already served; Design A)", gaps(seconds, hasStaleAnswers))
	firstTried := map[string]int{}
	for _, answer := range run.GatewayAnswers {
		if answer.Retried() {
			firstTried[answer.Upstreams[0]]++
		}
	}
	rows := [][]string{}
	for _, upstream := range slices.Sorted(maps.Keys(firstTried)) {
		rows = append(rows, []string{upstream, strconv.Itoa(firstTried[upstream])})
	}
	report.line("Retried searches by the instance tried first: %d.", len(rows))
	report.line("")
	if len(rows) > 0 {
		report.table([]string{"Instance tried first", "Retried searches"}, rows)
	}
	report.line("The gateway logs whole seconds: its counts per window start at the second the window starts in. " +
		"k6 counts a retried search that ended well as answered.")
	report.line("")
}

func hasRetries(second Second) bool {
	return second.Retried > 0
}

func hasStaleAnswers(second Second) bool {
	return second.StaleAnswers > 0
}

func fixed(value float64, decimals int) string {
	return strconv.FormatFloat(value, 'f', decimals, 64)
}

func latency(stats LoadStats, duration time.Duration) string {
	if stats.Succeeded == 0 {
		return "—"
	}
	return fixed(milliseconds(duration), 1)
}

type period struct {
	From int
	To   int
}

func isWithoutService(second Second) bool {
	return second.Clients > 0 && second.Succeeded == 0
}

func hasFailures(second Second) bool {
	return second.Failed > 0
}

func gaps(seconds []Second, matches func(Second) bool) []period {
	periods := []period{}
	for _, second := range seconds {
		if !matches(second) {
			continue
		}
		if last := len(periods) - 1; last >= 0 && periods[last].To == second.Offset-1 {
			periods[last].To = second.Offset
			continue
		}
		periods = append(periods, period{From: second.Offset, To: second.Offset})
	}
	return periods
}

func (report *markdown) periods(title string, periods []period) {
	if len(periods) == 0 {
		report.line("- %s: none.", title)
		report.line("")
		return
	}
	total := 0
	text := ""
	for position, found := range periods {
		total += found.To - found.From + 1
		if position < listedRowsLimit {
			text += fmt.Sprintf(" [%d, %d]", found.From, found.To)
		}
	}
	report.line("- %s: %d s in %d periods:%s", title, total, len(periods), text)
	report.line("")
}

func (report *markdown) pools(run Run) {
	kill, restore, healthy := run.FirstKill(), run.FirstRestore(), run.LastHealthy()
	if kill.IsZero() {
		return
	}
	ready := poolChanges(readyPoints(run.ReadyChanges()), kill, restore)
	routing := poolChanges(routingPoints(run.Membership), kill, restore)
	rows := [][]string{
		{"Size before the fault → while down", sizes(ready), sizes(routing)},
		{"First left (s after the kill)", delay(ready.FirstLeft, kill), delay(routing.FirstLeft, kill)},
		{"All failed ones left (s after the kill)", delay(ready.AllLeft, kill), delay(routing.AllLeft, kill)},
		{"First back (s after healthy)", delay(ready.FirstBack, healthy), delay(routing.FirstBack, healthy)},
		{"All back (s after healthy)", delay(ready.AllBack, healthy), delay(routing.AllBack, healthy)},
	}
	report.line("## Readiness and routing (§3.3)")
	report.line("")
	report.table([]string{"", "Ready instances (probe)", "Routing pool (gateway)"}, rows)
	report.line("Kill: the first kill started; healthy: the last failed machine passed its health checks again. " +
		"A negative delay means the pool changed before that moment.")
	report.line("")
}

func sizes(changes PoolChanges) string {
	if !changes.Observed {
		return "not recorded"
	}
	return fmt.Sprintf("%d → %d", changes.Before, changes.Smallest)
}

func delay(moment time.Time, reference time.Time) string {
	if moment.IsZero() || reference.IsZero() {
		return "—"
	}
	return fixed(moment.Sub(reference).Seconds(), 3)
}

func (report *markdown) integrity(run Run) {
	steps := []string{}
	for _, step := range []string{"reconcile-during", "reconcile-after"} {
		if len(run.Controls[step].Reconciled) > 0 {
			steps = append(steps, step)
		}
	}
	if len(steps) == 0 {
		return
	}
	report.line("## Integrity (§5.3)")
	report.line("")
	report.table(append([]string{"Books"}, steps...), integrityRows(run, steps))
	last := run.Controls[steps[len(steps)-1]]
	report.listed("Tasks with more than one attempt ("+last.Step+")", last.Retried,
		[]string{"kind", "book_id", "attempts", "state", "owner", "claimed_at", "completed_at", "last_error"})
	if run.Block.Kind() == "fault" && retriedTasks(last) == 0 {
		report.line("**Warning:** no task was in flight on the failed machines: takeover not observed. " +
			"The batch must be submitted just before the kill (DECISIONS.md #28); repeat the run (RUNBOOK.md).")
		report.line("")
	}
	if last.Step == "reconcile-after" && last.Reconciled["stale"] != "" && last.Reconciled["stale"] != "0" {
		report.line("**Warning:** %s books are still stale after the restoration: the instances have not loaded the latest "+
			"snapshot yet. Stale is not lost, but the run did not settle before reconcile-after.", last.Reconciled["stale"])
		report.line("")
	}
	report.listed("Books not intact ("+last.Step+")", last.NotIntact, []string{"book_id", "class", "details", "ingest", "index"})
}

// retriedTasks is the reconciliation's own count of retried tasks or, without it, the listed ones.
func retriedTasks(log ControlLog) int {
	if count, err := strconv.Atoi(log.Reconciled["retried_tasks"]); err == nil {
		return count
	}
	return len(log.Retried)
}

func integrityRows(run Run, steps []string) [][]string {
	rows := [][]string{}
	keys := append(append([]string{"books"}, integrityClasses...), "retried_tasks", "stored_books")
	for _, key := range keys {
		row := []string{key}
		for _, step := range steps {
			row = append(row, run.Controls[step].Reconciled[key])
		}
		rows = append(rows, row)
	}
	for _, key := range []string{"unlisted", "unchecked_digests"} {
		row := []string{key}
		for _, step := range steps {
			row = append(row, strconv.Itoa(len(parseList(run.Controls[step].Reconciled[key]))))
		}
		rows = append(rows, row)
	}
	return rows
}

func (report *markdown) listed(title string, records []map[string]string, columns []string) {
	report.line("%s: %d.", title, len(records))
	report.line("")
	if len(records) == 0 {
		return
	}
	rows := [][]string{}
	for _, record := range records[:min(len(records), listedRowsLimit)] {
		row := []string{}
		for _, column := range columns {
			row = append(row, record[column])
		}
		rows = append(rows, row)
	}
	report.table(columns, rows)
}

func (report *markdown) batch(run Run) {
	finished := run.Controls["batch"].BatchFinished
	if len(finished) == 0 {
		return
	}
	settled, _ := parseTime(finished["settled_at"])
	rows := [][]string{{"Submitted (s)", run.relative(run.Controls["batch"].Submitted)}, {"Visible everywhere (s)", run.relative(settled)}}
	for _, key := range []string{"books", "ingested", "indexed", "visible_on_all", "failed", "never_visible", "freshness_median",
		"freshness_p95", "freshness_max", "ingest_books_per_second", "index_postings_per_second", "probe_queries", "probe_query_errors"} {
		rows = append(rows, []string{key, finished[key]})
	}
	report.line("## Batch %s (freshness)", finished["batch"])
	report.line("")
	report.table([]string{"", ""}, rows)
}

func (report *markdown) errors(run Run) {
	messages := []string{}
	for _, step := range []string{"batch", "reconcile-during", "reconcile-after"} {
		for _, message := range run.Controls[step].Errors {
			messages = append(messages, "- control "+step+": "+message)
		}
	}
	if len(messages) == 0 {
		return
	}
	report.line("## Errors of the control steps")
	report.line("")
	for _, message := range messages {
		report.line("%s", message)
	}
}
