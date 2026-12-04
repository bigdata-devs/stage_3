package runreport

import (
	"bufio"
	"io"
	"time"
)

// ReadyChange is one change of the ready search instances the freshness probe logged: the time,
// on the clock of the control module, and the instances ready from then on.
type ReadyChange struct {
	At        time.Time
	Instances []string
}

// ControlLog is what one control step of a block logged (control-<step>.txt): the changes of the
// ready search instances, when the batch was submitted, the attributes of the batch and
// reconcile summaries, the books not intact, the tasks retried and the errors that stopped it.
type ControlLog struct {
	Step          string
	ReadyChanges  []ReadyChange
	Submitted     time.Time
	BatchFinished map[string]string
	Reconciled    map[string]string
	NotIntact     []map[string]string
	Retried       []map[string]string
	Errors        []string
}

// ParseControl reads the log of the control step named step.
func ParseControl(step string, reader io.Reader) (ControlLog, error) {
	log := ControlLog{Step: step, ReadyChanges: []ReadyChange{}, BatchFinished: map[string]string{},
		Reconciled: map[string]string{}, NotIntact: []map[string]string{}, Retried: []map[string]string{}, Errors: []string{}}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		log.add(parseLogfmt(scanner.Text()))
	}
	return log, scanner.Err()
}

func (log *ControlLog) add(fields map[string]string) {
	at, _ := parseTime(fields["time"])
	switch fields["msg"] {
	case "[CONTROL] ready search instances":
		log.ReadyChanges = append(log.ReadyChanges, ReadyChange{At: at, Instances: parseList(fields["instances"])})
	case "[CONTROL] batch submitted":
		log.Submitted = at
	case "[CONTROL] batch finished":
		log.BatchFinished = fields
	case "[CONTROL] reconcile finished":
		log.Reconciled = fields
	case "[CONTROL] book not intact":
		log.NotIntact = append(log.NotIntact, fields)
	case "[CONTROL] task retried":
		log.Retried = append(log.Retried, fields)
	}
	if fields["level"] == "ERROR" {
		log.Errors = append(log.Errors, fields["msg"]+": "+fields["error"])
	}
}

// InstanceNodes maps each search instance the batch saw to the node that runs it.
func (log ControlLog) InstanceNodes() map[string]string {
	return parseMap(log.BatchFinished["instances"])
}
