package runreport

import (
	"slices"
	"strings"
	"time"
)

// Run is everything collected for one block: block.txt, the fault records of the failed
// machines, the log of every control step, the k6 samples and reports, the resource samples of
// every machine, the gateway's routing changes and request lines, the thread counts each worker reported and the
// clock offsets. AlignClocks moves every
// time onto the clock of the machine that ran the block.
type Run struct {
	ID             string
	Block          Block
	Faults         []Fault
	Controls       map[string]ControlLog
	K6             K6Samples
	Reports        []K6Report
	Samples        []Sample
	Membership     []MembershipChange
	GatewayAnswers []GatewayAnswer
	GatewayMachine string
	Threads        []WorkerThreads
	Offsets        map[string]time.Duration
	UnalignedFrom  []string
}

// Event is something that happened during the block, with its time and a short name.
type Event struct {
	At   time.Time
	Name string
}

// AlignClocks shifts the fault records, the resource samples and the gateway changes by the
// clock offset of the machine that wrote them, and lists in UnalignedFrom the machines with no
// known offset.
func (run *Run) AlignClocks() {
	run.UnalignedFrom = []string{}
	for position := range run.Faults {
		run.Faults[position].shift(run.offsetOf(run.Faults[position].Machine))
	}
	offsets := map[string]time.Duration{}
	for _, sample := range run.Samples {
		offsets[sample.Machine] = run.offsetOf(sample.Machine)
	}
	shiftSamples(run.Samples, offsets)
	if run.GatewayMachine == "" {
		return
	}
	offset := run.offsetOf(run.GatewayMachine)
	for position := range run.Membership {
		run.Membership[position].At = shifted(run.Membership[position].At, offset)
	}
	for position := range run.GatewayAnswers {
		run.GatewayAnswers[position].At = shifted(run.GatewayAnswers[position].At, offset)
	}
}

func (run *Run) offsetOf(machine string) time.Duration {
	offset, known := run.Offsets[machine]
	if !known && machine != run.Block.Settings["machine"] && !slices.Contains(run.UnalignedFrom, machine) {
		run.UnalignedFrom = append(run.UnalignedFrom, machine)
	}
	return offset
}

// ReadyChanges lists, in time order, every change of the ready search instances the control
// steps logged.
func (run Run) ReadyChanges() []ReadyChange {
	changes := []ReadyChange{}
	for _, log := range run.Controls {
		changes = append(changes, log.ReadyChanges...)
	}
	slices.SortFunc(changes, func(left, right ReadyChange) int { return left.At.Compare(right.At) })
	return changes
}

// Events lists, in time order, the kills and restorations, the batch submission and settling,
// the start of every control step and every change of the ready instances and the routing pool.
func (run Run) Events() []Event {
	events := run.faultEvents()
	events = append(events, run.controlEvents()...)
	for _, change := range run.ReadyChanges() {
		events = append(events, Event{At: change.At, Name: "ready " + strings.Join(change.Instances, ",")})
	}
	for _, change := range run.Membership {
		events = append(events, Event{At: change.At, Name: "routing " + strings.Join(change.Backends, ",")})
	}
	slices.SortStableFunc(events, func(left, right Event) int { return left.At.Compare(right.At) })
	return events
}

func (run Run) faultEvents() []Event {
	events := []Event{}
	for _, fault := range run.Faults {
		for _, event := range []Event{{fault.KillStarted, "kill " + fault.Machine}, {fault.RestoreStarted, "restore " + fault.Machine},
			{fault.Healthy, "healthy " + fault.Machine}, {fault.RestoreFailed, "restore failed " + fault.Machine}} {
			if !event.At.IsZero() {
				events = append(events, event)
			}
		}
	}
	return events
}

func (run Run) controlEvents() []Event {
	events := []Event{}
	for step := range run.Controls {
		if started, found := run.Block.Times["control_"+step+"_started_at"]; found {
			events = append(events, Event{At: started, Name: "control " + step})
		}
	}
	if batch, found := run.Controls["batch"]; found && !batch.Submitted.IsZero() {
		events = append(events, Event{At: batch.Submitted, Name: "batch submitted"})
	}
	if settled, isTime := parseTime(run.Controls["batch"].BatchFinished["settled_at"]); isTime {
		events = append(events, Event{At: settled, Name: "batch visible everywhere"})
	}
	return events
}

// FirstKill is the earliest kill of the block, or zero when no machine was failed.
func (run Run) FirstKill() time.Time {
	return earliest(run.Faults, func(fault Fault) time.Time { return fault.KillStarted })
}

// FirstRestore is the earliest start of a restoration, or zero.
func (run Run) FirstRestore() time.Time {
	return earliest(run.Faults, func(fault Fault) time.Time { return fault.RestoreStarted })
}

// LastHealthy is the time the last failed machine was healthy again, or zero when one never was.
func (run Run) LastHealthy() time.Time {
	last := time.Time{}
	for _, fault := range run.Faults {
		if fault.Healthy.IsZero() {
			return time.Time{}
		}
		if fault.Healthy.After(last) {
			last = fault.Healthy
		}
	}
	return last
}

func earliest(faults []Fault, moment func(Fault) time.Time) time.Time {
	first := time.Time{}
	for _, fault := range faults {
		if at := moment(fault); !at.IsZero() && (first.IsZero() || at.Before(first)) {
			first = at
		}
	}
	return first
}
