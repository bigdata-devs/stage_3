package runreport

import (
	"bufio"
	"io"
	"strings"
	"time"
)

// Fault is what scripts/fault.sh recorded on one failed machine: when the kill was planned,
// started and finished, which containers it killed, and when the restoration was planned,
// started and ended healthy (or gave up). Times are read on that machine's clock.
type Fault struct {
	Machine        string
	PlannedKill    time.Time
	KillStarted    time.Time
	KillFinished   time.Time
	Killed         []string
	PlannedRestore time.Time
	RestoreStarted time.Time
	Healthy        time.Time
	RestoreFailed  time.Time
}

// ParseFault reads a fault-<machine>.txt. When it holds several kills, the last one counts.
func ParseFault(reader io.Reader) (Fault, error) {
	fault := Fault{Killed: []string{}}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		key, value, _ := strings.Cut(strings.TrimSpace(scanner.Text()), " ")
		fault.add(key, value)
	}
	return fault, scanner.Err()
}

func (fault *Fault) add(key string, value string) {
	if key == "machine" {
		fault.Machine = value
	}
	if key == "killed" {
		fault.Killed = parseList(value)
	}
	if target := fault.timeField(key); target != nil {
		if moment, isTime := parseTime(value); isTime {
			*target = moment
		}
	}
}

func (fault *Fault) timeField(key string) *time.Time {
	fields := map[string]*time.Time{
		"planned_kill_at": &fault.PlannedKill, "kill_started_at": &fault.KillStarted, "kill_finished_at": &fault.KillFinished,
		"planned_restore_at": &fault.PlannedRestore, "restore_started_at": &fault.RestoreStarted,
		"healthy_at": &fault.Healthy, "restore_failed_at": &fault.RestoreFailed,
	}
	return fields[key]
}

func (fault *Fault) shift(offset time.Duration) {
	for _, moment := range []*time.Time{&fault.PlannedKill, &fault.KillStarted, &fault.KillFinished, &fault.PlannedRestore,
		&fault.RestoreStarted, &fault.Healthy, &fault.RestoreFailed} {
		*moment = shifted(*moment, offset)
	}
}

func shifted(moment time.Time, offset time.Duration) time.Time {
	if moment.IsZero() {
		return moment
	}
	return moment.Add(-offset)
}
