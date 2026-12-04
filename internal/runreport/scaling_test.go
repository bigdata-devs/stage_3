package runreport

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"
)

const k6ReportJSON = `{"profile":{"ramp_duration":"10s","hold_duration":"30s","p95_slo_ms":500},
"levels":[{"vus":1,"requests":300,"throughput_rps":10,"avg_ms":100,"p95_ms":150,"max_ms":200,"error_rate":0},
{"vus":25,"requests":6000,"throughput_rps":%RPS%,"avg_ms":250,"p95_ms":%P95%,"max_ms":900,"error_rate":0.002}],
"shards":[{"vus":25,"shard":"lower","requests":3000,"avg_ms":240,"p95_ms":400,"max_ms":800}],
"k6":{"setup_data":{"startedAt":"2026-12-04T10:00:00Z"}}}`

const samplesCSV = `time,machine,scope,name,cpu_cores,mem_mb,mem_limit_mb,net_rx_mb,net_tx_mb,block_read_mb,block_write_mb,cpu_mhz
2026-12-04T10:00:12Z,pc-1424,host,pc-1424,,1000,16000,100,50,,,
2026-12-04T10:00:15Z,pc-1424,host,pc-1424,2.0,1000,16000,110,60,,,
2026-12-04T10:00:15Z,pc-1424,container,search,1.5,400,16000,5,5,,,
2026-12-04T10:00:15Z,pc-1427,host,pc-1427,3.0,500,16000,0,0,,,
2026-12-04T10:00:21Z,pc-1424,host,pc-1424,4.0,2000,16000,130,80,,,
2026-12-04T10:00:21Z,pc-1427,host,pc-1427,3.0,500,16000,0,0,,,
`

func levelReport(t *testing.T, step string, rps string, p95 string) K6Report {
	t.Helper()
	body := strings.NewReplacer("%RPS%", rps, "%P95%", p95).Replace(k6ReportJSON)
	report, err := ParseK6Report(step, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func scalingRun(t *testing.T) Run {
	t.Helper()
	samples, err := ParseSamples(strings.NewReader(samplesCSV))
	if err != nil {
		t.Fatal(err)
	}
	block := Block{Settings: map[string]string{"block": "scaling", "machine": "pc-1427", "machine_kind": "loadgen"},
		Times: map[string]time.Time{"second_0": origin}, Exits: map[string]int{}}
	return Run{ID: "scaling-a-base", Block: block, Controls: map[string]ControlLog{}, Offsets: map[string]time.Duration{},
		Reports: []K6Report{levelReport(t, "levels-2", "110", "480"), levelReport(t, "levels-1", "90", "460"),
			levelReport(t, "levels-3", "100", "470")}, Samples: samples}
}

func TestHoldWindowFollowsTheRampsAndHoldsBeforeTheLevel(t *testing.T) {
	report := levelReport(t, "levels-1", "100", "470")

	window := report.HoldWindow(1)

	if !window.From.Equal(second(50)) || !window.To.Equal(second(80)) || window.Name != "levels-1, 25 clients" {
		t.Fatalf("window %+v", window)
	}
}

func TestParseSamplesMarksTheFirstRowWithoutCPU(t *testing.T) {
	samples, err := ParseSamples(strings.NewReader(samplesCSV))

	if err != nil || len(samples) != 6 || samples[0].HasCPU || !samples[1].HasCPU || samples[1].NetRxMB != 110 {
		t.Fatalf("samples %+v, error %v", samples, err)
	}
}

func TestEstimateUsesStudentT(t *testing.T) {
	value := estimate([]float64{90, 100, 110})

	if value.Mean != 100 || math.Abs(value.HalfWidth-4.303*10/math.Sqrt(3)) > 1e-9 || value.N != 3 {
		t.Fatalf("estimate %+v", value)
	}
}

func TestScalingLevelsJoinTheRepetitionsInStepOrder(t *testing.T) {
	levels := ScalingLevels(scalingRun(t))

	if len(levels) != 2 || levels[1].VUs != 25 || levels[1].Throughput.Mean != 100 || levels[1].P95MS.Mean != 470 {
		t.Fatalf("levels %+v", levels)
	}
	if levels[1].Windows[0].Name != "levels-1, 25 clients" || math.Abs(levels[1].LittleRatio()-1) > 1e-9 {
		t.Fatalf("windows %v, Little %v", levels[1].Windows, levels[1].LittleRatio())
	}
}

func TestCapacityIsTheFastestLevelWithinTheGuarantee(t *testing.T) {
	levels := ScalingLevels(scalingRun(t))

	best, found := Capacity(levels, 500)
	_, foundStrict := Capacity(levels, 100)

	if !found || best.VUs != 25 || foundStrict {
		t.Fatalf("capacity %+v found %v, strict found %v", best, found, foundStrict)
	}
}

func TestClusterUseLeavesTheLoadGeneratorOut(t *testing.T) {
	run := scalingRun(t)
	window := Window{Name: "w", From: second(10), To: second(30)}

	use := clusterUse("w", []Window{window}, run.Samples, run.loadGenerator())

	if use.Machines != 1 || use.CPUCores != 3 || use.MemMB != 4000.0/3 || math.Abs(use.NetMBps-60.0/9) > 1e-9 {
		t.Fatalf("use %+v", use)
	}
}

func TestWriteSummaryReportsScalingAndResources(t *testing.T) {
	output := &bytes.Buffer{}

	if err := WriteSummary(output, scalingRun(t), []Second{}); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"## Scaling levels (§4.2)", "| 25 | 3 | 100.0 ± 24.8 |", "**Capacity with guarantee:** 100.0 ± 24.8",
		"| 25 | lower | 9000 |", "without the load generator pc-1427", "Load generator pc-1427"} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("summary lacks %q:\n%s", expected, output.String())
		}
	}
}

func TestWriteResourcesListsEveryWindowAndMachine(t *testing.T) {
	output := &bytes.Buffer{}

	if err := WriteResources(output, Resources(scalingRun(t))); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `"levels-1, 1 clients",pc-1424,host,pc-1424,3,3.000,1333.3,6.667`) {
		t.Fatalf("resources:\n%s", output.String())
	}
}
