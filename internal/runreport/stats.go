package runreport

import (
	"math"
	"slices"
	"time"
)

// LoadStats condenses the searches of a period: how many were sent, answered with HTTP 200,
// failed and timed out, and the median, p95 and maximum time of the answered ones.
type LoadStats struct {
	Requests  int
	Succeeded int
	Failed    int
	TimedOut  int
	Median    time.Duration
	P95       time.Duration
	Max       time.Duration
}

func loadStats(requests []Request) LoadStats {
	stats := LoadStats{Requests: len(requests)}
	durations := []time.Duration{}
	for _, request := range requests {
		if request.Succeeded() {
			stats.Succeeded++
			durations = append(durations, request.Duration)
			continue
		}
		stats.Failed++
		if request.TimedOut() {
			stats.TimedOut++
		}
	}
	slices.Sort(durations)
	stats.Median, stats.P95 = percentile(durations, 0.50), percentile(durations, 0.95)
	if len(durations) > 0 {
		stats.Max = durations[len(durations)-1]
	}
	return stats
}

func percentile(sorted []time.Duration, fraction float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(fraction*float64(len(sorted)))) - 1
	return sorted[max(rank, 0)]
}

// ErrorRate is the share of searches that failed, between 0 and 1.
func (stats LoadStats) ErrorRate() float64 {
	if stats.Requests == 0 {
		return 0
	}
	return float64(stats.Failed) / float64(stats.Requests)
}

func requestsBetween(requests []Request, from time.Time, to time.Time) []Request {
	selected := []Request{}
	for _, request := range requests {
		if !request.At.Before(from) && request.At.Before(to) {
			selected = append(selected, request)
		}
	}
	return selected
}

func milliseconds(duration time.Duration) float64 {
	return float64(duration.Microseconds()) / 1000
}
