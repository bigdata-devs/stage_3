package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	_ "net/http/pprof"
	"time"
)

const (
	responseMargin      = 10 * time.Second
	searchWriteTimeout  = 15 * time.Second
	shutdownGracePeriod = 30 * time.Second
)

func newServer(config workerConfig, router http.Handler) *http.Server {
	return &http.Server{
		Addr:              config.address,
		Handler:           withRequestIdentity(config.node, router),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      writeTimeout(config),
		IdleTimeout:       60 * time.Second,
	}
}

func writeTimeout(config workerConfig) time.Duration {
	timeouts := map[role]time.Duration{
		ingestionRole: config.ingestion.limits.Timeout + responseMargin,
		indexingRole:  config.indexing.rebuildTimeout + responseMargin,
		searchRole:    searchWriteTimeout,
	}
	longest := time.Duration(0)
	for _, assigned := range config.roles {
		longest = max(longest, timeouts[assigned])
	}
	return longest
}

func serve(ctx context.Context, server *http.Server, worker presence) error {
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", server.Addr, err)
	}
	listenErrors := make(chan error, 1)
	go func() { listenErrors <- server.Serve(listener) }()
	slog.Info("[WORKER] listening", "address", server.Addr)
	joined := worker.join(ctx)
	select {
	case err := <-listenErrors:
		return err
	case <-ctx.Done():
		<-joined
		worker.leave()
		return shutdown(server)
	}
}

func shutdown(server *http.Server) error {
	slog.Info("[WORKER] shutting down", "grace_period", shutdownGracePeriod)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func startProfiler(address string) (func(), error) {
	if address == "" {
		return func() {}, nil
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen pprof profiler on %s: %w", address, err)
	}
	go func() {
		if serveErr := http.Serve(listener, nil); serveErr != nil {
			slog.Info("[WORKER] pprof profiler stopped", "error", serveErr)
		}
	}()
	slog.Info("[WORKER] pprof profiler listening", "profiles", "http://"+address+"/debug/pprof/")
	return func() { _ = listener.Close() }, nil
}
