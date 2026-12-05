// Command runreport turns the collected results of one experiment block (DECISIONS.md #28) into
// a second-by-second timeline (timeline.csv), a summary (summary.md) and, when the machines sent
// their samples.csv, the mean resource use per window (resources.csv), all written into the run
// folder:
//
//	go run ./cmd/runreport results/<run_id>
//
// The run folder is the one scripts/collect.sh accept fills, one folder per machine; a folder
// that holds block.txt itself also works. An optional clocks.txt in it gives each machine's
// clock offset, in milliseconds, against the machine that ran the block.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"boogle-engine/internal/runreport"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: runreport <run folder>")
		os.Exit(2)
	}
	if err := report(os.Args[1]); err != nil {
		slog.Error("[RUNREPORT] stopped", "error", err)
		os.Exit(1)
	}
}

func report(runFolder string) error {
	run, err := loadRun(runFolder)
	if err != nil {
		return err
	}
	run.AlignClocks()
	seconds := runreport.BuildTimeline(run)
	if err := writeFile(filepath.Join(runFolder, "timeline.csv"), func(file *os.File) error {
		return runreport.WriteTimeline(file, seconds)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(runFolder, "summary.md"), func(file *os.File) error {
		return runreport.WriteSummary(file, run, seconds)
	}); err != nil {
		return err
	}
	if err := writeResources(runFolder, run); err != nil {
		return err
	}
	slog.Info("[RUNREPORT] written", "run", run.ID, "seconds", len(seconds), "requests", len(run.K6.Requests),
		"faults", len(run.Faults), "control_steps", len(run.Controls), "gateway_changes", len(run.Membership), "gateway_answers", len(run.GatewayAnswers),
		"k6_reports", len(run.Reports), "samples", len(run.Samples), "unaligned_clocks", run.UnalignedFrom)
	return nil
}

func writeResources(runFolder string, run runreport.Run) error {
	if len(run.Samples) == 0 {
		return nil
	}
	return writeFile(filepath.Join(runFolder, "resources.csv"), func(file *os.File) error {
		return runreport.WriteResources(file, runreport.Resources(run))
	})
}

func writeFile(path string, write func(*os.File) error) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := write(file); err != nil {
		file.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	return file.Close()
}
