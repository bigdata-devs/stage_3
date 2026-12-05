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

	"boogle-engine/internal/health"
	"boogle-engine/internal/logctx"
)

func main() {
	slog.SetDefault(slog.New(logctx.NewHandler(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))))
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
	if config.snapshot.exportFile != "" {
		return exportSnapshot(config.snapshot.exportFile)
	}
	logConcurrency(context.Background(), config)
	datamart, err := openDatamart()
	if err != nil {
		return err
	}
	defer datamart.close()
	parts, err := mountRoles(config, datamart)
	if err != nil {
		return err
	}
	worker, err := newPresence(config, parts.health)
	if err != nil {
		return err
	}
	stopProfiler, err := startProfiler(config.pprofAddress)
	if err != nil {
		return err
	}
	defer stopProfiler()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopLoops := startLoops(ctx, parts.loops)
	defer stopLoops()
	return serve(ctx, newServer(config, parts.router), worker)
}

func mountRoles(config workerConfig, datamart datamartConnection) (*workerParts, error) {
	mounts := map[role]func(*workerParts, workerConfig, datamartConnection) error{
		ingestionRole: mountIngestion,
		indexingRole:  mountIndexing,
		searchRole:    mountSearch,
	}
	parts := &workerParts{
		router: http.NewServeMux(),
		loops:  []backgroundLoop{},
		health: health.NewHandler(config.node, health.DefaultProbeBudget),
	}
	for _, assigned := range config.roles {
		if err := mounts[assigned](parts, config, datamart); err != nil {
			return nil, fmt.Errorf("start the %s role: %w", assigned, err)
		}
	}
	parts.health.Register(parts.router)
	return parts, nil
}
