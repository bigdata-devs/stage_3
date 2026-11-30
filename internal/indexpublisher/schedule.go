package indexpublisher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"boogle-engine/internal/logctx"
	"boogle-engine/internal/models"
	"boogle-engine/internal/tasks"
)

const (
	reasonQuiet        = "quiet"
	reasonMaxWait      = "max_wait"
	reasonIndexVersion = "index_version"
)

// ErrInvalidRule means a publication rule without a positive quiet time, maximum wait and check
// interval.
var ErrInvalidRule = errors.New("the publication rule needs a positive quiet time, maximum wait and check interval")

// Rule decides when the published snapshot is due a successor (DECISIONS.md #25): Quiet after the
// last index update it misses, or MaxWait after the first one, whichever comes first.
type Rule struct {
	Quiet   time.Duration
	MaxWait time.Duration
}

// SchedulerPorts are what the publication rule reads and writes; Pointer and Clock are the ones
// the publisher uses.
type SchedulerPorts struct {
	Pointer  Pointer
	Clock    Clock
	Activity IndexActivity
	Versions IndexVersions
	Queue    PublishQueue
}

// Scheduler applies the publication rule every interval and submits the next publish task when
// it is due. Every scheduler of the cluster submits the same task ID, so they need no leader.
type Scheduler struct {
	ports    SchedulerPorts
	rule     Rule
	interval time.Duration
}

type verdict struct {
	reason  string
	changes IndexChanges
}

// NewScheduler builds a scheduler that applies rule every interval.
func NewScheduler(ports SchedulerPorts, rule Rule, interval time.Duration) (Scheduler, error) {
	if ports.Pointer == nil || ports.Clock == nil || ports.Activity == nil || ports.Versions == nil || ports.Queue == nil {
		return Scheduler{}, ErrMissingPort
	}
	if rule.Quiet <= 0 || rule.MaxWait <= 0 || interval <= 0 {
		return Scheduler{}, ErrInvalidRule
	}
	return Scheduler{ports: ports, rule: rule, interval: interval}, nil
}

// Run applies the rule until ctx is cancelled.
func (scheduler Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(scheduler.interval)
	defer ticker.Stop()
	for {
		if err := scheduler.check(ctx); err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "[PUBLISH] publication rule check failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (scheduler Scheduler) check(ctx context.Context) error {
	current, err := scheduler.ports.Pointer.PublishedSnapshot(ctx)
	if err != nil {
		return fmt.Errorf("read the snapshot pointer: %w", err)
	}
	decided, err := scheduler.judge(ctx, current)
	if err != nil || decided.reason == "" {
		return err
	}
	return scheduler.request(ctx, current.Sequence+1, decided)
}

func (scheduler Scheduler) judge(ctx context.Context, current Published) (verdict, error) {
	changes, err := scheduler.ports.Activity.IndexedSince(ctx, current.ExportedFrom)
	if err != nil {
		return verdict{}, fmt.Errorf("read the index updates since %s: %w", current.ExportedFrom.Format(time.RFC3339Nano), err)
	}
	version, err := scheduler.ports.Versions.PublishedVersion(ctx)
	if err != nil {
		return verdict{}, fmt.Errorf("read the published index version: %w", err)
	}
	now, err := scheduler.ports.Clock.ServerTime(ctx)
	if err != nil {
		return verdict{}, fmt.Errorf("read the store time: %w", err)
	}
	versionMoved := current.Sequence > 0 && version != current.IndexVersion
	return verdict{reason: scheduler.rule.reason(changes, versionMoved, now), changes: changes}, nil
}

func (rule Rule) reason(changes IndexChanges, versionMoved bool, now time.Time) string {
	switch {
	case versionMoved:
		return reasonIndexVersion
	case changes.Last.IsZero():
		return ""
	case now.Sub(changes.First) >= rule.MaxWait:
		return reasonMaxWait
	case now.Sub(changes.Last) >= rule.Quiet:
		return reasonQuiet
	default:
		return ""
	}
}

func (scheduler Scheduler) request(ctx context.Context, sequence int, decided verdict) error {
	id := tasks.IDFor(tasks.KindPublish, models.BookID(sequence))
	ctx = logctx.With(ctx, "task_id", id, "snapshot_sequence", sequence)
	added, err := scheduler.ports.Queue.Submit(ctx, tasks.KindPublish, []models.BookID{models.BookID(sequence)})
	if err != nil {
		return fmt.Errorf("submit %s: %w", id, err)
	}
	if added > 0 {
		slog.InfoContext(ctx, "[PUBLISH] publication requested", "reason", decided.reason,
			"first_unpublished", decided.changes.First, "last_unpublished", decided.changes.Last)
		return nil
	}
	reopened, err := scheduler.ports.Queue.ResetFailedTask(ctx, id, scheduler.rule.MaxWait)
	if err != nil {
		return fmt.Errorf("offer %s again: %w", id, err)
	}
	if reopened {
		slog.InfoContext(ctx, "[PUBLISH] failed publication offered again", "reason", decided.reason, "failed_for_at_least", scheduler.rule.MaxWait)
	}
	return nil
}
