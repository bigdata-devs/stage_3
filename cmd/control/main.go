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
	"time"

	"boogle-engine/internal/control"
	"boogle-engine/internal/control/httpclient"
	"boogle-engine/internal/logctx"
	"boogle-engine/internal/models"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/oracle"
)

const pollInterval = time.Second

func main() {
	slog.SetDefault(slog.New(logctx.NewHandler(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))))
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		slog.Error("control stopped", "error", err)
		os.Exit(1)
	}
}

func run(arguments []string) error {
	config, err := parseConfig(arguments)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if config.checkQueries != "" {
		return checkQueries(ctx, config)
	}
	client, err := connectDatamart(ctx)
	if err != nil {
		return err
	}
	defer closeDatamart(client)
	board := mongodb.NewTaskQueue(client)
	if config.verify {
		return verifyIndexed(ctx, config, board)
	}
	if config.batch != "" {
		return runBatch(ctx, config, board)
	}
	if config.reconcile {
		return runReconcile(ctx, config, client, board)
	}
	if config.publish {
		return requestPublish(ctx, config, board, mongodb.NewSnapshotPointer(client))
	}
	candidates, err := gatherCandidates(ctx, config, board)
	if err != nil {
		return err
	}
	return coordinate(ctx, config, board, candidates)
}

func connectDatamart(ctx context.Context) (mongodb.Client, error) {
	client, err := mongodb.Connect(ctx, mongodb.ConfigFromEnvironment(), mongodb.DefaultConnectTimeout)
	if err != nil {
		return mongodb.Client{}, fmt.Errorf("connect to the task list: %w", err)
	}
	slog.Info("[CONTROL] task list connected", "datamart", client.Describe())
	return client, nil
}

func closeDatamart(client mongodb.Client) {
	if err := client.Close(context.Background()); err != nil {
		slog.Error("[CONTROL] close datamart", "error", err)
	}
}

func verifyIndexed(ctx context.Context, config controlConfig, board mongodb.TaskQueue) error {
	verifier, err := control.NewVerifier(board, httpclient.NewSearchClient(config.searchURL, config.requestTimeout))
	if err != nil {
		return err
	}
	_, err = verifier.Verify(ctx)
	return err
}

func requestPublish(ctx context.Context, config controlConfig, board mongodb.TaskQueue, pointer mongodb.SnapshotPointer) error {
	request, err := control.NewPublishRequest(board, pointer, pollInterval)
	if err != nil {
		return err
	}
	waitCtx, cancel := context.WithTimeout(ctx, config.waitTimeout)
	defer cancel()
	startedAt := time.Now()
	published, err := request.Run(waitCtx)
	if err != nil {
		return err
	}
	slog.Info("[CONTROL] snapshot published", "published_sequence", published.Sequence, "index_version", published.IndexVersion,
		"books", published.Books, "postings", published.Postings, "bytes", published.Bytes, "key", published.Key,
		"sha256", published.SHA256, "elapsed", time.Since(startedAt).Round(time.Millisecond))
	return nil
}

func checkQueries(ctx context.Context, config controlConfig) error {
	expectations, err := readExpectations(config.checkQueries)
	if err != nil {
		return err
	}
	checker, err := control.NewQueryChecker(httpclient.NewSearchClient(config.searchURL, config.requestTimeout))
	if err != nil {
		return err
	}
	slog.Info("[CONTROL] checking queries", "file", config.checkQueries, "queries", len(expectations.Queries),
		"search_url", config.searchURL)
	_, err = checker.Check(ctx, expectations)
	return err
}

func readExpectations(path string) (oracle.Expectations, error) {
	file, err := os.Open(path)
	if err != nil {
		return oracle.Expectations{}, err
	}
	defer file.Close()
	return oracle.ReadExpectations(file)
}

func gatherCandidates(ctx context.Context, config controlConfig, board mongodb.TaskQueue) ([]models.BookID, error) {
	candidates := config.bookIDs
	if config.retryFailed {
		reset, err := board.ResetFailed(ctx)
		if err != nil {
			return []models.BookID{}, err
		}
		slog.Info("[CONTROL] failed tasks offered again", "books", len(reset))
		candidates = append(candidates, reset...)
	}
	if !config.discover {
		return candidates, nil
	}
	discoverer, err := control.NewDiscoverer(httpclient.NewIngestionClient(config.ingestionURL, config.requestTimeout))
	if err != nil {
		return []models.BookID{}, err
	}
	return discoverer.Discover(ctx, candidates)
}

func coordinate(ctx context.Context, config controlConfig, board mongodb.TaskQueue, candidates []models.BookID) error {
	coordinator, err := control.NewCoordinator(board, pollInterval)
	if err != nil {
		return err
	}
	slog.Info("[CONTROL] starting run", "books", len(candidates), "wait_timeout", config.waitTimeout)
	waitCtx, cancel := context.WithTimeout(ctx, config.waitTimeout)
	defer cancel()
	startedAt := time.Now()
	summary, err := coordinator.Run(waitCtx, candidates)
	logSummary(summary, time.Since(startedAt))
	if err != nil {
		return fmt.Errorf("run stopped before every book was indexed or failed: %w", err)
	}
	return nil
}

func logSummary(summary control.Summary, elapsed time.Duration) {
	settled := summary.Indexed + summary.Failed
	slog.Info("[CONTROL] run finished",
		"indexed", summary.Indexed,
		"skipped", summary.Skipped,
		"failed", summary.Failed,
		"pending", summary.Pending,
		"elapsed", elapsed.Round(time.Millisecond),
		"books_per_second", fmt.Sprintf("%.2f", float64(summary.Indexed)/elapsed.Seconds()),
		"ingest_step_total", summary.IngestElapsed.Round(time.Millisecond),
		"ingest_step_avg", averageStepDuration(summary.IngestElapsed, settled),
		"index_step_total", summary.IndexElapsed.Round(time.Millisecond),
		"index_step_avg", averageStepDuration(summary.IndexElapsed, settled),
		"books", summary.Total(),
	)
}

func averageStepDuration(total time.Duration, books int) time.Duration {
	if books == 0 {
		return 0
	}
	return (total / time.Duration(books)).Round(time.Millisecond)
}
