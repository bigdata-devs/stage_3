package runreport

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// LevelResult is one concurrency level of a k6 report: the clients, the searches sent, the
// searches per second over the time the level was held, the times of the answered searches in
// milliseconds and the share of failed searches.
type LevelResult struct {
	VUs           int     `json:"vus"`
	Requests      int     `json:"requests"`
	ThroughputRPS float64 `json:"throughput_rps"`
	AvgMS         float64 `json:"avg_ms"`
	MedMS         float64 `json:"med_ms"`
	P95MS         float64 `json:"p95_ms"`
	P99MS         float64 `json:"p99_ms"`
	MaxMS         float64 `json:"max_ms"`
	ErrorRate     float64 `json:"error_rate"`
}

// ShardResult is the latency of the searches of one level that touch one Design B shard (lower,
// upper, both or none of the split term; a control in Design A).
type ShardResult struct {
	VUs      int     `json:"vus"`
	Shard    string  `json:"shard"`
	Requests int     `json:"requests"`
	AvgMS    float64 `json:"avg_ms"`
	P95MS    float64 `json:"p95_ms"`
	MaxMS    float64 `json:"max_ms"`
}

// K6Report is the JSON report test/load/search_benchmark.js wrote for one k6 step of a block:
// when its scenario started (the end of setup), its ramp and hold, its p95 objective and the
// results per level and per shard.
type K6Report struct {
	Step      string
	StartedAt time.Time
	Ramp      time.Duration
	Hold      time.Duration
	P95SLOMS  float64
	Levels    []LevelResult
	Shards    []ShardResult
}

type k6ReportFile struct {
	Profile struct {
		RampDuration string  `json:"ramp_duration"`
		HoldDuration string  `json:"hold_duration"`
		P95SLOMS     float64 `json:"p95_slo_ms"`
	} `json:"profile"`
	Levels []LevelResult `json:"levels"`
	Shards []ShardResult `json:"shards"`
	K6     struct {
		SetupData struct {
			StartedAt string `json:"startedAt"`
		} `json:"setup_data"`
	} `json:"k6"`
}

// ParseK6Report reads the k6-<step>.json of the step named step.
func ParseK6Report(step string, reader io.Reader) (K6Report, error) {
	file := k6ReportFile{}
	if err := json.NewDecoder(reader).Decode(&file); err != nil {
		return K6Report{}, fmt.Errorf("decode the k6 report: %w", err)
	}
	ramp, rampErr := time.ParseDuration(file.Profile.RampDuration)
	hold, holdErr := time.ParseDuration(file.Profile.HoldDuration)
	startedAt, isTime := parseTime(file.K6.SetupData.StartedAt)
	if rampErr != nil || holdErr != nil || !isTime {
		return K6Report{}, fmt.Errorf("the k6 report of %s lacks its ramp, hold or start (%q, %q, %q)", step,
			file.Profile.RampDuration, file.Profile.HoldDuration, file.K6.SetupData.StartedAt)
	}
	return K6Report{Step: step, StartedAt: startedAt, Ramp: ramp, Hold: hold, P95SLOMS: file.Profile.P95SLOMS,
		Levels: nonNil(file.Levels), Shards: nonNil(file.Shards)}, nil
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

// HoldWindow is the period the level at position was held: each level ramps up, then holds.
func (report K6Report) HoldWindow(position int) Window {
	from := report.StartedAt.Add(time.Duration(position+1)*report.Ramp + time.Duration(position)*report.Hold)
	return Window{Name: fmt.Sprintf("%s, %d clients", report.Step, report.Levels[position].VUs), From: from, To: from.Add(report.Hold)}
}
