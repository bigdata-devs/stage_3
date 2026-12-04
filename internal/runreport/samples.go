package runreport

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"
)

// Sample is one row of a machine's samples.csv (deploy/sampler/sample.sh): when it was taken, the
// machine, whether it is the computer (scope host) or a container, the CPU in use in cores (HasCPU
// is false on the first row of a computer, which has no earlier reading to compare with), the
// memory in use and the cumulative network received and sent, in MB.
type Sample struct {
	At       time.Time
	Machine  string
	Scope    string
	Name     string
	CPUCores float64
	HasCPU   bool
	MemMB    float64
	NetRxMB  float64
	NetTxMB  float64
}

// ParseSamples reads a samples.csv; rows it cannot read are skipped.
func ParseSamples(reader io.Reader) ([]Sample, error) {
	rows := csv.NewReader(reader)
	rows.FieldsPerRecord = -1
	header, err := rows.Read()
	if err != nil {
		return []Sample{}, fmt.Errorf("read the samples header: %w", err)
	}
	columns := columnIndex(header)
	samples := []Sample{}
	for {
		row, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return samples, nil
		}
		if err != nil {
			return samples, fmt.Errorf("read a samples row: %w", err)
		}
		if sample, valid := parseSample(columns, row); valid {
			samples = append(samples, sample)
		}
	}
}

func parseSample(columns k6Columns, row []string) (Sample, bool) {
	at, isTime := parseTime(columns.value(row, "time"))
	if !isTime {
		return Sample{}, false
	}
	number := func(name string) float64 {
		value, _ := strconv.ParseFloat(columns.value(row, name), 64)
		return value
	}
	return Sample{At: at, Machine: columns.value(row, "machine"), Scope: columns.value(row, "scope"),
		Name: columns.value(row, "name"), CPUCores: number("cpu_cores"), HasCPU: columns.value(row, "cpu_cores") != "", MemMB: number("mem_mb"),
		NetRxMB: number("net_rx_mb"), NetTxMB: number("net_tx_mb")}, true
}

// Usage is the mean use of one computer or container over a window: the samples it had, the CPU
// cores and memory in use, and the network it received plus sent, in MB/s (zero with fewer than two
// samples, since it comes from the difference of the cumulative counters).
type Usage struct {
	Window   string
	Machine  string
	Scope    string
	Name     string
	Samples  int
	CPUCores float64
	MemMB    float64
	NetMBps  float64
}

type usageKey struct {
	machine string
	scope   string
	name    string
}

func usageIn(samples []Sample, window Window) []Usage {
	grouped := map[usageKey][]Sample{}
	order := []usageKey{}
	for _, sample := range samples {
		if sample.At.Before(window.From) || !sample.At.Before(window.To) {
			continue
		}
		key := usageKey{machine: sample.Machine, scope: sample.Scope, name: sample.Name}
		if _, seen := grouped[key]; !seen {
			order = append(order, key)
		}
		grouped[key] = append(grouped[key], sample)
	}
	usages := make([]Usage, 0, len(order))
	for _, key := range order {
		usages = append(usages, meanUsage(window.Name, key, grouped[key]))
	}
	return usages
}

func meanUsage(window string, key usageKey, samples []Sample) Usage {
	usage := Usage{Window: window, Machine: key.machine, Scope: key.scope, Name: key.name, Samples: len(samples)}
	usage.CPUCores = meanCPU(samples)
	for _, sample := range samples {
		usage.MemMB += sample.MemMB / float64(len(samples))
	}
	usage.NetMBps = networkRate(samples)
	return usage
}

func meanCPU(samples []Sample) float64 {
	total, counted := 0.0, 0
	for _, sample := range samples {
		if sample.HasCPU {
			total, counted = total+sample.CPUCores, counted+1
		}
	}
	if counted == 0 {
		return 0
	}
	return total / float64(counted)
}

func networkRate(samples []Sample) float64 {
	first, last := samples[0], samples[0]
	for _, sample := range samples {
		if sample.At.Before(first.At) {
			first = sample
		}
		if sample.At.After(last.At) {
			last = sample
		}
	}
	elapsed := last.At.Sub(first.At).Seconds()
	if elapsed <= 0 {
		return 0
	}
	return max(0, (last.NetRxMB+last.NetTxMB-first.NetRxMB-first.NetTxMB)/elapsed)
}
