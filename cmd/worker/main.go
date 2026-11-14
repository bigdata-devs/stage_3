package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		slog.Error("[WORKER] stopped", "error", err)
		os.Exit(1)
	}
}

func run(arguments []string) error {
	config, err := parseConfig(arguments)
	if err != nil {
		return err
	}
	slog.SetDefault(slog.Default().With("node", config.node, "roles", config.roles.String()))
	datamart, err := openDatamartFor(config.roles)
	if err != nil {
		return err
	}
	defer datamart.close()
	router := http.NewServeMux()
	if err := mountRoles(router, config, datamart); err != nil {
		return err
	}
	stopProfiler, err := startProfiler(config.pprofAddress)
	if err != nil {
		return err
	}
	defer stopProfiler()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, newServer(config, router))
}

func mountRoles(router *http.ServeMux, config workerConfig, datamart datamartConnection) error {
	mounts := map[role]func(*http.ServeMux, workerConfig, datamartConnection) error{
		ingestionRole: mountIngestion,
		indexingRole:  mountIndexing,
		searchRole:    mountSearch,
	}
	for _, assigned := range config.roles {
		if err := mounts[assigned](router, config, datamart); err != nil {
			return fmt.Errorf("start the %s role: %w", assigned, err)
		}
	}
	return nil
}
