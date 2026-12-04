package runreport

import (
	"encoding/csv"
	"io"
	"slices"
	"strconv"
	"time"
)

const loadGeneratorKind = "loadgen"

// ClusterUse is what the computers of the cluster used together over one or more windows: CPU
// cores, memory and network, summed over the computers and averaged over the windows. The machine
// that ran the block is left out when block.txt says it is the load generator.
type ClusterUse struct {
	Name     string
	CPUCores float64
	MemMB    float64
	NetMBps  float64
	Machines int
}

// ResourceWindows are the periods the resources are averaged over: the hold of every level of
// every repetition and the update step of a scaling block, or the windows of any other block.
func ResourceWindows(run Run) []Window {
	if len(run.LevelReports()) == 0 {
		return Windows(run)
	}
	windows := []Window{}
	for _, level := range ScalingLevels(run) {
		windows = append(windows, level.Windows...)
	}
	if update, found := run.updateWindow(); found {
		windows = append(windows, update)
	}
	return windows
}

func (run Run) updateWindow() (Window, bool) {
	for _, report := range run.Reports {
		if report.Step != "update" || len(report.Levels) == 0 {
			continue
		}
		window := report.HoldWindow(0)
		if finished, found := run.Block.Times["k6_update_finished_at"]; found && finished.Before(window.To) {
			window.To = finished
		}
		window.Name = "update batch, " + strconv.Itoa(report.Levels[0].VUs) + " clients"
		return window, true
	}
	return Window{}, false
}

// Resources lists the mean use of every computer and container in every resource window.
func Resources(run Run) []Usage {
	usages := []Usage{}
	for _, window := range ResourceWindows(run) {
		usages = append(usages, usageIn(run.Samples, window)...)
	}
	return usages
}

func (run Run) loadGenerator() string {
	if run.Block.Settings["machine_kind"] == loadGeneratorKind {
		return run.Block.Settings["machine"]
	}
	return ""
}

func clusterUse(name string, windows []Window, samples []Sample, excluded string) ClusterUse {
	total := ClusterUse{Name: name}
	for _, window := range windows {
		machines := 0
		for _, usage := range usageIn(samples, window) {
			if usage.Scope != "host" || usage.Machine == excluded {
				continue
			}
			machines++
			total.CPUCores += usage.CPUCores / float64(len(windows))
			total.MemMB += usage.MemMB / float64(len(windows))
			total.NetMBps += usage.NetMBps / float64(len(windows))
		}
		total.Machines = max(total.Machines, machines)
	}
	return total
}

// WriteResources writes the mean use of every computer and container in every resource window as
// CSV.
func WriteResources(writer io.Writer, usages []Usage) error {
	rows := csv.NewWriter(writer)
	if err := rows.Write([]string{"window", "machine", "scope", "name", "samples", "cpu_cores", "mem_mb", "net_mb_s"}); err != nil {
		return err
	}
	for _, usage := range usages {
		if err := rows.Write([]string{usage.Window, usage.Machine, usage.Scope, usage.Name, strconv.Itoa(usage.Samples),
			fixed(usage.CPUCores, 3), fixed(usage.MemMB, 1), fixed(usage.NetMBps, 3)}); err != nil {
			return err
		}
	}
	rows.Flush()
	return rows.Error()
}

func shiftSamples(samples []Sample, offsets map[string]time.Duration) {
	for position := range samples {
		samples[position].At = shifted(samples[position].At, offsets[samples[position].Machine])
	}
}

type resourceGroup struct {
	name    string
	windows []Window
}

func resourceGroups(run Run) []resourceGroup {
	if len(run.LevelReports()) == 0 {
		groups := []resourceGroup{}
		for _, window := range Windows(run) {
			groups = append(groups, resourceGroup{name: window.Name, windows: []Window{window}})
		}
		return groups
	}
	groups := []resourceGroup{}
	for _, level := range ScalingLevels(run) {
		groups = append(groups, resourceGroup{name: strconv.Itoa(level.VUs) + " clients", windows: level.Windows})
	}
	if update, found := run.updateWindow(); found {
		groups = append(groups, resourceGroup{name: update.Name, windows: []Window{update}})
	}
	return groups
}

func sampledMachines(samples []Sample) []string {
	machines := []string{}
	for _, sample := range samples {
		if sample.Scope == "host" && !slices.Contains(machines, sample.Machine) {
			machines = append(machines, sample.Machine)
		}
	}
	slices.Sort(machines)
	return machines
}

func machineSamples(samples []Sample, machine string) []Sample {
	chosen := []Sample{}
	for _, sample := range samples {
		if sample.Machine == machine {
			chosen = append(chosen, sample)
		}
	}
	return chosen
}
