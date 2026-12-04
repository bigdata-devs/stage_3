package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

const usage = `usage: corpus <command> [flags]

commands:
  select   pick the corpus books from the Gutenberg catalog, fill the mirror, write the manifest
  fetch    download into the mirror every manifest book it lacks, checking each checksum
  verify   check the mirror against the manifest without downloading anything
  serve    serve the mirror over HTTP with the Gutenberg cache URL layout
  expect   compute the expected search results of corpus/queries.txt for some corpus sets
  split-term  print the term that splits the index of some corpus sets in two halves of postings
  workload    measure the search vocabulary on the corpus and write the load benchmark's workload file

run "corpus <command> -h" for the flags of a command`

var errUsage = errors.New("invalid command line")

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if errors.Is(err, errUsage) {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		slog.Error("[CORPUS] command failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, arguments []string) error {
	if len(arguments) == 0 {
		return errUsage
	}
	commands := map[string]func(context.Context, []string) error{
		"select":     runSelect,
		"fetch":      runFetch,
		"verify":     runVerify,
		"serve":      runServe,
		"expect":     runExpect,
		"split-term": runSplitTerm,
		"workload":   runWorkload,
	}
	command, found := commands[arguments[0]]
	if !found {
		return errUsage
	}
	return command(ctx, arguments[1:])
}
