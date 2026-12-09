package main

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"boogle-engine/internal/runreport"
)

var (
	controlStepFile = regexp.MustCompile(`^control-([a-z][a-z-]*)\.txt$`)
	k6ReportFile    = regexp.MustCompile(`^k6-([a-z0-9][a-z0-9-]*)\.json$`)
)

type machineFolder struct {
	path    string
	machine string
}

func loadRun(runFolder string) (runreport.Run, error) {
	folders, err := machineFolders(runFolder)
	if err != nil {
		return runreport.Run{}, err
	}
	driver, err := drivingFolder(folders)
	if err != nil {
		return runreport.Run{}, err
	}
	run := runreport.Run{ID: filepath.Base(filepath.Clean(runFolder)), Controls: map[string]runreport.ControlLog{},
		Faults: []runreport.Fault{}, Membership: []runreport.MembershipChange{}, GatewayAnswers: []runreport.GatewayAnswer{},
		Offsets: map[string]time.Duration{},
		Reports: []runreport.K6Report{}, Samples: []runreport.Sample{}, Threads: []runreport.WorkerThreads{}}
	if run.Block, err = readWith(filepath.Join(driver.path, "block.txt"), runreport.ParseBlock); err != nil {
		return run, err
	}
	for _, load := range []func(*runreport.Run) error{
		func(run *runreport.Run) error { return loadControls(run, driver.path) },
		func(run *runreport.Run) error { return loadK6(run, driver.path) },
		func(run *runreport.Run) error { return loadK6Reports(run, driver.path) },
		func(run *runreport.Run) error { return loadSamples(run, folders) },
		func(run *runreport.Run) error { return loadFaults(run, folders) },
		func(run *runreport.Run) error { return loadGateway(run, folders) },
		func(run *runreport.Run) error { return loadThreads(run, folders) },
		func(run *runreport.Run) error { return loadClocks(run, runFolder) },
	} {
		if err := load(&run); err != nil {
			return run, err
		}
	}
	return run, nil
}

func machineFolders(runFolder string) ([]machineFolder, error) {
	entries, err := os.ReadDir(runFolder)
	if err != nil {
		return []machineFolder{}, err
	}
	folders := []machineFolder{{path: runFolder}}
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, machineFolder{path: filepath.Join(runFolder, entry.Name()), machine: entry.Name()})
		}
	}
	return folders, nil
}

func drivingFolder(folders []machineFolder) (machineFolder, error) {
	found := []machineFolder{}
	for _, folder := range folders {
		if _, err := os.Stat(filepath.Join(folder.path, "block.txt")); err == nil {
			found = append(found, folder)
		}
	}
	if len(found) != 1 {
		return machineFolder{}, fmt.Errorf("want exactly one block.txt in the run folder or its machine folders, found %d", len(found))
	}
	return found[0], nil
}

func readWith[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	file, err := os.Open(path)
	if err != nil {
		var empty T
		return empty, err
	}
	defer file.Close()
	value, err := parse(file)
	if err != nil {
		return value, fmt.Errorf("read %s: %w", path, err)
	}
	return value, nil
}

func readLogWith[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	if !strings.HasSuffix(path, ".gz") {
		return readWith(path, parse)
	}
	return readWith(path, func(reader io.Reader) (T, error) {
		unzipped, err := gzip.NewReader(reader)
		if err != nil {
			var empty T
			return empty, err
		}
		defer unzipped.Close()
		return parse(unzipped)
	})
}

func containerLogs(folder string, pattern string) []string {
	compressed, _ := filepath.Glob(filepath.Join(folder, pattern+".txt.gz"))
	plain, _ := filepath.Glob(filepath.Join(folder, pattern+".txt"))
	paths := append([]string{}, compressed...)
	for _, path := range plain {
		if !slices.Contains(compressed, path+".gz") {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths
}

func loadControls(run *runreport.Run, folder string) error {
	paths, _ := filepath.Glob(filepath.Join(folder, "control-*.txt"))
	for _, path := range paths {
		match := controlStepFile.FindStringSubmatch(filepath.Base(path))
		if match == nil {
			continue
		}
		log, err := readWith(path, func(reader io.Reader) (runreport.ControlLog, error) { return runreport.ParseControl(match[1], reader) })
		if err != nil {
			return err
		}
		run.Controls[match[1]] = log
	}
	return nil
}

func loadK6(run *runreport.Run, folder string) error {
	paths, _ := filepath.Glob(filepath.Join(folder, "k6-*-raw.csv.gz"))
	for _, path := range paths {
		samples, err := readWith(path, parseGzippedK6)
		if err != nil {
			return err
		}
		run.K6.Requests = append(run.K6.Requests, samples.Requests...)
		run.K6.Clients = append(run.K6.Clients, samples.Clients...)
	}
	return nil
}

func loadK6Reports(run *runreport.Run, folder string) error {
	paths, _ := filepath.Glob(filepath.Join(folder, "k6-*.json"))
	for _, path := range paths {
		match := k6ReportFile.FindStringSubmatch(filepath.Base(path))
		if match == nil {
			continue
		}
		report, err := readWith(path, func(reader io.Reader) (runreport.K6Report, error) { return runreport.ParseK6Report(match[1], reader) })
		if err != nil {
			return err
		}
		run.Reports = append(run.Reports, report)
	}
	return nil
}

func loadSamples(run *runreport.Run, folders []machineFolder) error {
	for _, folder := range folders {
		samples, err := readWith(filepath.Join(folder.path, "samples.csv"), runreport.ParseSamples)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		run.Samples = append(run.Samples, samples...)
	}
	return nil
}

func parseGzippedK6(reader io.Reader) (runreport.K6Samples, error) {
	unzipped, err := gzip.NewReader(reader)
	if err != nil {
		return runreport.K6Samples{}, err
	}
	defer unzipped.Close()
	samples, err := runreport.ParseK6Raw(unzipped)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return samples, nil
	}
	return samples, err
}

func loadFaults(run *runreport.Run, folders []machineFolder) error {
	for _, folder := range folders {
		paths, _ := filepath.Glob(filepath.Join(folder.path, "fault-*.txt"))
		for _, path := range paths {
			fault, err := readWith(path, runreport.ParseFault)
			if err != nil {
				return err
			}
			if fault.Machine == "" {
				fault.Machine = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "fault-"), ".txt")
			}
			run.Faults = append(run.Faults, fault)
		}
	}
	return nil
}

func loadGateway(run *runreport.Run, folders []machineFolder) error {
	for _, folder := range folders {
		paths := containerLogs(folder.path, "*nginx*")
		if len(paths) == 0 {
			continue
		}
		gateway, err := readLogWith(paths[0], runreport.ParseGateway)
		if err != nil {
			return err
		}
		run.Membership, run.GatewayAnswers, run.GatewayMachine = gateway.Membership, gateway.Answers, folder.machine
		if folder.machine == "" {
			run.GatewayMachine = run.Block.Settings["machine"]
		}
		return nil
	}
	return nil
}

func loadThreads(run *runreport.Run, folders []machineFolder) error {
	for _, folder := range folders {
		for _, path := range containerLogs(folder.path, "*worker*") {
			starts, err := readLogWith(path, runreport.ParseWorkerThreads)
			if err != nil {
				return err
			}
			if len(starts) == 0 {
				continue
			}
			last := starts[len(starts)-1]
			last.Machine = folder.machine
			if folder.machine == "" {
				last.Machine = run.Block.Settings["machine"]
			}
			run.Threads = append(run.Threads, last)
		}
	}
	return nil
}

func loadClocks(run *runreport.Run, runFolder string) error {
	offsets, err := readWith(filepath.Join(runFolder, "clocks.txt"), runreport.ParseClocks)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	run.Offsets = offsets
	return err
}
