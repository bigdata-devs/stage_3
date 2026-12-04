package runreport

import (
	"fmt"
	"strconv"
)

func (report *markdown) scaling(run Run) {
	levels := ScalingLevels(run)
	if len(levels) == 0 {
		return
	}
	objective := run.P95Objective()
	rows := [][]string{}
	for _, level := range levels {
		rows = append(rows, []string{strconv.Itoa(level.VUs), strconv.Itoa(level.Throughput.N), withInterval(level.Throughput, 1),
			withInterval(level.AvgMS, 1), withInterval(level.P95MS, 1), fixed(level.MaxMS, 1), fixed(100*level.ErrorRate, 2),
			fixed(level.LittleRatio(), 2), guaranteeCell(level, objective)})
	}
	report.line("## Scaling levels (§4.2)")
	report.line("")
	report.line("Mean over the repetitions ± the half-width of its 95 %% confidence interval (Student's t).")
	report.line("")
	report.table([]string{"Clients", "Repetitions", "Searches/s", "Mean ms", "p95 ms", "Max ms", "Error %",
		"Little (rps × mean / clients)", fmt.Sprintf("p95 ≤ %.0f ms, errors < 1 %%", objective)}, rows)
	report.capacity(run, levels, objective)
	report.shards(run)
}

func withInterval(value Estimate, decimals int) string {
	if value.N < 2 {
		return fixed(value.Mean, decimals)
	}
	return fixed(value.Mean, decimals) + " ± " + fixed(value.HalfWidth, decimals)
}

func guaranteeCell(level LevelSummary, objective float64) string {
	if level.MeetsGuarantee(objective) {
		return "yes"
	}
	return "no"
}

func (report *markdown) capacity(run Run, levels []LevelSummary, objective float64) {
	best, found := Capacity(levels, objective)
	if !found {
		report.line("**Capacity with guarantee:** no level keeps p95 ≤ %.0f ms with fewer than 1 %% errors.", objective)
		report.line("")
		return
	}
	use := clusterUse("capacity", best.Windows, run.Samples, run.loadGenerator())
	report.line("**Capacity with guarantee:** %s searches/s at %d clients (p95 %s ms).", withInterval(best.Throughput, 1),
		best.VUs, withInterval(best.P95MS, 1))
	if use.Machines > 0 && best.Throughput.Mean > 0 {
		report.line("**Cost per capacity:** %.2f CPU cores and %.0f MB of memory per 1,000 searches/s (the cluster used "+
			"%.2f cores and %.0f MB on %d computers).", 1000*use.CPUCores/best.Throughput.Mean, 1000*use.MemMB/best.Throughput.Mean,
			use.CPUCores, use.MemMB, use.Machines)
	}
	report.line("")
}

func (report *markdown) shards(run Run) {
	latencies := ShardLatencies(run)
	if len(latencies) == 0 {
		return
	}
	rows := [][]string{}
	for _, latency := range latencies {
		rows = append(rows, []string{strconv.Itoa(latency.VUs), latency.Shard, strconv.Itoa(latency.Requests),
			withInterval(latency.AvgMS, 1), withInterval(latency.P95MS, 1)})
	}
	report.line("### Latency by Design B shard")
	report.line("")
	report.line("Searches whose words all sit below the split term, above it, on both sides, or none (a lone stop word). " +
		"In Design A this is a control.")
	report.line("")
	report.table([]string{"Clients", "Shard", "Searches", "Mean ms", "p95 ms"}, rows)
}

func (report *markdown) resources(run Run) {
	if len(run.Samples) == 0 {
		report.line("## Resources (§4.2)")
		report.line("")
		report.line("No samples.csv in the run folder.")
		report.line("")
		return
	}
	report.line("## Resources (§4.2)")
	report.line("")
	report.clusterTable(run)
	report.machineTable(run)
	if generator := run.loadGenerator(); generator != "" {
		report.loadGeneratorTable(run, generator)
	}
	report.line("Every computer and container, window by window, is in resources.csv.")
	report.line("")
}

func (report *markdown) clusterTable(run Run) {
	rows := [][]string{}
	for _, group := range resourceGroups(run) {
		use := clusterUse(group.name, group.windows, run.Samples, run.loadGenerator())
		rows = append(rows, []string{group.name, strconv.Itoa(use.Machines), fixed(use.CPUCores, 2), fixed(use.MemMB, 0),
			fixed(use.NetMBps, 2)})
	}
	report.line("Whole cluster, computers summed%s:", generatorNote(run))
	report.line("")
	report.table([]string{"Window", "Computers", "CPU cores", "Memory MB", "Network MB/s"}, rows)
}

func generatorNote(run Run) string {
	if generator := run.loadGenerator(); generator != "" {
		return ", without the load generator " + generator
	}
	return ""
}

func (report *markdown) machineTable(run Run) {
	rows := [][]string{}
	for _, group := range resourceGroups(run) {
		for _, machine := range sampledMachines(run.Samples) {
			use := clusterUse(group.name, group.windows, machineSamples(run.Samples, machine), "")
			rows = append(rows, []string{group.name, machine, fixed(use.CPUCores, 2), fixed(use.MemMB, 0), fixed(use.NetMBps, 2)})
		}
	}
	report.line("Each computer:")
	report.line("")
	report.table([]string{"Window", "Computer", "CPU cores", "Memory MB", "Network MB/s"}, rows)
}

func (report *markdown) loadGeneratorTable(run Run, generator string) {
	rows := [][]string{}
	for _, group := range resourceGroups(run) {
		use := clusterUse(group.name, group.windows, machineSamples(run.Samples, generator), "")
		rows = append(rows, []string{group.name, fixed(use.CPUCores, 2), fixed(use.MemMB, 0)})
	}
	report.line("Load generator %s, to check it was not the bottleneck:", generator)
	report.line("")
	report.table([]string{"Window", "CPU cores", "Memory MB"}, rows)
}
