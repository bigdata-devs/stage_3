package runreport

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"time"
)

// Block is what scripts/block.sh wrote in block.txt: its settings, the UTC time of every step
// (second_0, k6_fault_started_at, control_batch_finished_at…) and the exit code of every step.
type Block struct {
	Settings map[string]string
	Times    map[string]time.Time
	Exits    map[string]int
}

// ParseBlock reads a block.txt. A line is a key and its value, a key and a time, a step exit
// code (<step>_exit) or several key and value pairs on one line.
func ParseBlock(reader io.Reader) (Block, error) {
	block := Block{Settings: map[string]string{}, Times: map[string]time.Time{}, Exits: map[string]int{}}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		block.addLine(strings.Fields(scanner.Text()))
	}
	return block, scanner.Err()
}

func (block Block) addLine(fields []string) {
	switch {
	case len(fields) < 2:
		return
	case len(fields) > 2 && len(fields)%2 == 0:
		for position := 0; position < len(fields); position += 2 {
			block.Settings[fields[position]] = fields[position+1]
		}
	case len(fields) == 2 && strings.HasSuffix(fields[0], "_exit"):
		if code, err := strconv.Atoi(fields[1]); err == nil {
			block.Exits[strings.TrimSuffix(fields[0], "_exit")] = code
		}
	default:
		block.addValue(fields[0], strings.Join(fields[1:], " "))
	}
}

func (block Block) addValue(key string, value string) {
	if moment, isTime := parseTime(value); isTime {
		block.Times[key] = moment
		return
	}
	block.Settings[key] = value
}

// Kind is the kind of block: scaling or fault.
func (block Block) Kind() string {
	return block.Settings["block"]
}

// FailedMachines lists the machines a fault block failed.
func (block Block) FailedMachines() []string {
	return parseList(block.Settings["failed"])
}

// Origin is second 0 of the block: the planned second 0 of a fault block, the start of any other.
func (block Block) Origin() time.Time {
	if origin, found := block.Times["second_0"]; found {
		return origin
	}
	return block.Times["block_started_at"]
}
