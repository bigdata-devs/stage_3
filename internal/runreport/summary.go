package runreport

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
)

const listedRowsLimit = 30

var integrityClasses = []string{"lost", "corrupt", "duplicated", "unpublished", "not_visible", "inaccessible", "stale", "failed",
	"in_progress", "intact"}

// Window is a period of the block the summary condenses on its own.
type Window struct {
	Name string
	From time.Time
	To   time.Time
}

// Windows cuts a fault block at the first kill, the first restoration and the time the last
// failed machine was healthy again: before, down, recovering and after. A block without faults is
// one window, from second 0 or the first search, whichever is later, to the last search.
func Windows(run Run) []Window {
	origin, end := run.Block.Origin(), lastRequest(run.K6.Requests)
	kill, restore, healthy := run.FirstKill(), run.FirstRestore(), run.LastHealthy()
	if kill.IsZero() {
		return []Window{{Name: "searches recorded per request", From: later(origin, firstRequest(run.K6.Requests)), To: end}}
	}
	windows := []Window{{Name: "before the fault", From: origin, To: kill}}
	if restore.IsZero() {
		return append(windows, Window{Name: "down", From: kill, To: end})
	}
	windows = append(windows, Window{Name: "down", From: kill, To: restore})
	if healthy.IsZero() {
		return append(windows, Window{Name: "recovering (never healthy)", From: restore, To: end})
	}
	return append(windows, Window{Name: "recovering", From: restore, To: healthy}, Window{Name: "after", From: healthy, To: end})
}

func firstRequest(requests []Request) time.Time {
	first := time.Time{}
	for _, request := range requests {
		if first.IsZero() || request.At.Before(first) {
			first = request.At
		}
	}
	return first
}

func later(left time.Time, right time.Time) time.Time {
	if right.After(left) {
		return right
	}
	return left
}

func lastRequest(requests []Request) time.Time {
	last := time.Time{}
	for _, request := range requests {
		if request.At.After(last) {
			last = request.At
		}
	}
	return last.Add(time.Millisecond)
}

// WriteSummary writes the summary of the run as Markdown: the block and its steps, the thread
// counts of every worker (§2.1), the fault
// timings, availability per window and the periods without service (§5.2), how the ready
// instances and the routing pool followed the fault (§3.3), the integrity reconciliations
// (§5.3), the batch's freshness and, when the run has them, the scaling levels with their
// capacity and the resources used (§4.2).
func WriteSummary(writer io.Writer, run Run, seconds []Second) error {
	report := &markdown{writer: writer}
	report.header(run)
	report.steps(run)
	report.threads(run)
	report.faults(run)
	report.availability(run, seconds)
	report.scaling(run)
	report.resources(run)
	report.pools(run)
	report.integrity(run)
	report.batch(run)
	report.errors(run)
	return report.err
}

type markdown struct {
	writer io.Writer
	err    error
}

func (report *markdown) line(format string, arguments ...any) {
	if report.err == nil {
		_, report.err = fmt.Fprintf(report.writer, format+"\n", arguments...)
	}
}

func (report *markdown) table(header []string, rows [][]string) {
	report.line("| %s |", strings.Join(header, " | "))
	report.line("|%s", strings.Repeat("---|", len(header)))
	for _, row := range rows {
		report.line("| %s |", strings.Join(row, " | "))
	}
	report.line("")
}

func (report *markdown) header(run Run) {
	block := run.Block
	report.line("# Run %s", run.ID)
	report.line("")
	rows := [][]string{{"Block", block.Kind() + ", batch " + block.Settings["batch"]}, {"Ran from", block.Settings["machine"] +
		" (" + block.Settings["hostname"] + ")"}, {"Second 0", stamp(block.Origin())}, {"Gateway", block.Settings["gateway"]},
		{"k6", block.Settings["k6"]}, {"Clocks", clockNote(run)}}
	if block.Kind() == "fault" {
		rows = slices.Insert(rows, 1, []string{"Failed machines", strings.Join(block.FailedMachines(), ", ")})
	}
	report.table([]string{"", ""}, rows)
	report.line("Times are seconds from second 0, on the clock of %s.", block.Settings["machine"])
	report.line("")
}

func clockNote(run Run) string {
	switch {
	case len(run.UnalignedFrom) > 0:
		return "no clocks.txt offset for " + strings.Join(run.UnalignedFrom, ", ") + ": taken as 0"
	case len(run.Offsets) > 0:
		return "records of other machines aligned with clocks.txt"
	default:
		return "every record comes from " + run.Block.Settings["machine"]
	}
}

func (report *markdown) steps(run Run) {
	rows := [][]string{}
	for _, step := range stepNames(run.Block) {
		rows = append(rows, []string{strings.Replace(step, "_", " ", 1), run.relative(run.Block.Times[step+"_started_at"]),
			run.relative(run.Block.Times[step+"_finished_at"]), exitCell(run.Block.Exits, step)})
	}
	report.line("## Steps")
	report.line("")
	report.table([]string{"Step", "Started (s)", "Finished (s)", "Exit"}, rows)
}

func stepNames(block Block) []string {
	names := []string{}
	for key := range block.Times {
		if step, isStart := strings.CutSuffix(key, "_started_at"); isStart && step != "block" {
			names = append(names, step)
		}
	}
	slices.SortFunc(names, func(left, right string) int {
		return block.Times[left+"_started_at"].Compare(block.Times[right+"_started_at"])
	})
	return names
}

func exitCell(exits map[string]int, step string) string {
	if code, found := exits[step]; found {
		return strconv.Itoa(code)
	}
	return ""
}

func (run Run) relative(moment time.Time) string {
	if moment.IsZero() {
		return "—"
	}
	return strconv.FormatFloat(moment.Sub(run.Block.Origin()).Seconds(), 'f', 3, 64)
}

func stamp(moment time.Time) string {
	if moment.IsZero() {
		return "—"
	}
	return moment.Format("2006-01-02T15:04:05.000Z")
}

func (report *markdown) faults(run Run) {
	if len(run.Faults) == 0 {
		return
	}
	rows := [][]string{}
	for _, fault := range run.Faults {
		rows = append(rows, []string{fault.Machine, run.relative(fault.PlannedKill), run.relative(fault.KillStarted),
			strings.Join(fault.Killed, ", "), run.relative(fault.RestoreStarted), run.relative(fault.Healthy),
			span(fault.KillStarted, fault.Healthy)})
	}
	report.line("## Fault")
	report.line("")
	report.table([]string{"Machine", "Planned kill", "Kill started", "Killed containers", "Restore started", "Healthy", "Down for (s)"}, rows)
}

func span(from time.Time, to time.Time) string {
	if from.IsZero() || to.IsZero() {
		return "—"
	}
	return strconv.FormatFloat(to.Sub(from).Seconds(), 'f', 3, 64)
}
