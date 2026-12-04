package runreport

import (
	"math"
	"slices"
	"strings"
)

const guaranteedErrorRate = 0.01

var studentT95 = []float64{12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365, 2.306, 2.262, 2.228}

// Estimate is the mean of a figure over the repetitions and the half-width of its 95 %
// confidence interval (Student's t; zero with a single repetition).
type Estimate struct {
	Mean      float64
	HalfWidth float64
	N         int
}

func estimate(values []float64) Estimate {
	result := Estimate{N: len(values)}
	if len(values) == 0 {
		return result
	}
	for _, value := range values {
		result.Mean += value / float64(len(values))
	}
	if len(values) < 2 {
		return result
	}
	variance := 0.0
	for _, value := range values {
		variance += (value - result.Mean) * (value - result.Mean) / float64(len(values)-1)
	}
	result.HalfWidth = tQuantile(len(values)-1) * math.Sqrt(variance/float64(len(values)))
	return result
}

func tQuantile(degrees int) float64 {
	if degrees <= len(studentT95) {
		return studentT95[degrees-1]
	}
	return 1.96
}

// LevelSummary condenses one client level over the repetitions of a scaling block: searches per
// second, mean and p95 time of the answered searches, the largest maximum, the mean error rate
// and the hold window of every repetition.
type LevelSummary struct {
	VUs        int
	Throughput Estimate
	AvgMS      Estimate
	P95MS      Estimate
	MaxMS      float64
	ErrorRate  float64
	Windows    []Window
}

// MeetsGuarantee reports whether the level keeps its mean p95 within the objective and fails
// fewer than 1 % of the searches.
func (level LevelSummary) MeetsGuarantee(p95ObjectiveMS float64) bool {
	return level.P95MS.Mean <= p95ObjectiveMS && level.ErrorRate < guaranteedErrorRate
}

// LittleRatio checks Little's law: searches per second times the mean time, over the clients. It
// is near 1 when every client always has one search in flight and the measure is consistent.
func (level LevelSummary) LittleRatio() float64 {
	if level.VUs == 0 {
		return 0
	}
	return level.Throughput.Mean * level.AvgMS.Mean / 1000 / float64(level.VUs)
}

// LevelReports lists the k6 reports of the repetitions of a scaling block, in step order.
func (run Run) LevelReports() []K6Report {
	reports := []K6Report{}
	for _, report := range run.Reports {
		if strings.HasPrefix(report.Step, "levels-") {
			reports = append(reports, report)
		}
	}
	slices.SortFunc(reports, func(left, right K6Report) int { return strings.Compare(left.Step, right.Step) })
	return reports
}

// ScalingLevels condenses every client level over the repetitions, in the order of the levels.
func ScalingLevels(run Run) []LevelSummary {
	byVUs := map[int]*levelSamples{}
	order := []int{}
	for _, report := range run.LevelReports() {
		for position, level := range report.Levels {
			if byVUs[level.VUs] == nil {
				byVUs[level.VUs] = &levelSamples{}
				order = append(order, level.VUs)
			}
			byVUs[level.VUs].add(level, report.HoldWindow(position))
		}
	}
	summaries := make([]LevelSummary, 0, len(order))
	for _, vus := range order {
		summaries = append(summaries, byVUs[vus].summary(vus))
	}
	return summaries
}

type levelSamples struct {
	results []LevelResult
	windows []Window
}

func (samples *levelSamples) add(result LevelResult, window Window) {
	samples.results = append(samples.results, result)
	samples.windows = append(samples.windows, window)
}

func (samples levelSamples) summary(vus int) LevelSummary {
	figure := func(value func(LevelResult) float64) []float64 {
		values := []float64{}
		for _, result := range samples.results {
			values = append(values, value(result))
		}
		return values
	}
	summary := LevelSummary{VUs: vus, Windows: samples.windows,
		Throughput: estimate(figure(func(result LevelResult) float64 { return result.ThroughputRPS })),
		AvgMS:      estimate(figure(func(result LevelResult) float64 { return result.AvgMS })),
		P95MS:      estimate(figure(func(result LevelResult) float64 { return result.P95MS })),
		ErrorRate:  estimate(figure(func(result LevelResult) float64 { return result.ErrorRate })).Mean}
	for _, result := range samples.results {
		summary.MaxMS = max(summary.MaxMS, result.MaxMS)
	}
	return summary
}

// Capacity is the level with the most searches per second among those that meet the guarantee,
// and false when none does.
func Capacity(levels []LevelSummary, p95ObjectiveMS float64) (LevelSummary, bool) {
	best, found := LevelSummary{}, false
	for _, level := range levels {
		if level.MeetsGuarantee(p95ObjectiveMS) && (!found || level.Throughput.Mean > best.Throughput.Mean) {
			best, found = level, true
		}
	}
	return best, found
}

// P95Objective is the p95 objective the k6 reports were run with, 500 ms when they do not say.
func (run Run) P95Objective() float64 {
	for _, report := range run.Reports {
		if report.P95SLOMS > 0 {
			return report.P95SLOMS
		}
	}
	return 500
}

// ShardLatency is the mean, over the repetitions, of the latency of the searches of one level that
// touch one Design B shard.
type ShardLatency struct {
	VUs      int
	Shard    string
	Requests int
	AvgMS    Estimate
	P95MS    Estimate
}

// ShardLatencies condenses the per-shard latency of every level over the repetitions.
func ShardLatencies(run Run) []ShardLatency {
	type shardKey struct {
		vus   int
		shard string
	}
	grouped := map[shardKey][]ShardResult{}
	order := []shardKey{}
	for _, report := range run.LevelReports() {
		for _, shard := range report.Shards {
			key := shardKey{vus: shard.VUs, shard: shard.Shard}
			if _, seen := grouped[key]; !seen {
				order = append(order, key)
			}
			grouped[key] = append(grouped[key], shard)
		}
	}
	latencies := make([]ShardLatency, 0, len(order))
	for _, key := range order {
		latencies = append(latencies, shardLatency(key.vus, key.shard, grouped[key]))
	}
	return latencies
}

func shardLatency(vus int, shard string, results []ShardResult) ShardLatency {
	latency := ShardLatency{VUs: vus, Shard: shard}
	averages, p95s := []float64{}, []float64{}
	for _, result := range results {
		latency.Requests += result.Requests
		averages, p95s = append(averages, result.AvgMS), append(p95s, result.P95MS)
	}
	latency.AvgMS, latency.P95MS = estimate(averages), estimate(p95s)
	return latency
}
