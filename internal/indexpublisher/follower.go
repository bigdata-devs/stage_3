package indexpublisher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"boogle-engine/internal/memindex"
)

const (
	failureShared = "shared"
	failureLocal  = "local"
)

var (
	// ErrSnapshotMismatch means the bytes read from the object store are not the ones the pointer
	// announces: another size or another SHA-256.
	ErrSnapshotMismatch = errors.New("the snapshot read does not match the pointer")

	// ErrInvalidFollowerSettings means a follower without a positive interval and attempt timeout, or
	// with a maximum lag no longer than one attempt plus one interval, which would make a healthy
	// but slow download look like a stuck loop.
	ErrInvalidFollowerSettings = errors.New("the snapshot follower needs a positive interval and attempt timeout, and a maximum lag longer than both together")
)

// FollowerPorts are what a search instance reads the published snapshots from, and where it
// serves them.
type FollowerPorts struct {
	Pointer   PointerReader
	Snapshots SnapshotReader
	Target    VersionTarget
}

// FollowerSettings set how often the pointer is read, how long one attempt may take, and MaxLag,
// the T of DECISIONS.md #25: how long the instance may stay behind for a reason of its own.
type FollowerSettings struct {
	Interval       time.Duration
	AttemptTimeout time.Duration
	MaxLag         time.Duration
}

// Follower keeps a search instance on the published snapshot: it reads the pointer every interval,
// downloads a newer snapshot straight into memory, checks it against the pointer and swaps it in.
// Readiness applies DECISIONS.md #25: shared failures (pointer, object store, checksum) never make
// the instance unready, its own failures do once it is more than MaxLag behind.
type Follower struct {
	ports    FollowerPorts
	settings FollowerSettings
	now      func() time.Time
	mutex    sync.Mutex
	state    followerState
}

type followerState struct {
	started     time.Time
	lastAttempt time.Time
	loaded      Published
	latest      int
	behindSince time.Time
	failure     *updateFailure
}

type updateFailure struct {
	kind string
	err  error
}

func (failure *updateFailure) Error() string {
	return failure.err.Error()
}

func (failure *updateFailure) Unwrap() error {
	return failure.err
}

// NewFollower builds a follower with nothing loaded.
func NewFollower(ports FollowerPorts, settings FollowerSettings) (*Follower, error) {
	if ports.Pointer == nil || ports.Snapshots == nil || ports.Target == nil {
		return nil, ErrMissingPort
	}
	if settings.Interval <= 0 || settings.AttemptTimeout <= 0 || settings.MaxLag <= settings.AttemptTimeout+settings.Interval {
		return nil, ErrInvalidFollowerSettings
	}
	return &Follower{ports: ports, settings: settings, now: time.Now}, nil
}

// Run follows the pointer until ctx is cancelled.
func (follower *Follower) Run(ctx context.Context) {
	follower.mutex.Lock()
	follower.state.started = follower.now()
	follower.mutex.Unlock()
	ticker := time.NewTicker(follower.settings.Interval)
	defer ticker.Stop()
	for {
		follower.attempt(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (follower *Follower) attempt(ctx context.Context) {
	attemptCtx, cancel := context.WithTimeout(ctx, follower.settings.AttemptTimeout)
	defer cancel()
	err := follower.update(attemptCtx)
	if ctx.Err() != nil {
		return
	}
	follower.finish(ctx, err)
}

func (follower *Follower) update(ctx context.Context) error {
	target, err := follower.ports.Pointer.PublishedSnapshot(ctx)
	if err != nil {
		return &updateFailure{kind: failureShared, err: fmt.Errorf("look for a newer snapshot: %w", err)}
	}
	if !follower.learn(target) {
		return nil
	}
	started := follower.now()
	snapshot, err := follower.download(ctx, target)
	if err != nil {
		return err
	}
	downloaded := follower.now()
	index := memindex.New(snapshot)
	follower.ports.Target.Swap(target.Sequence, index)
	follower.loadedVersion(target)
	slog.InfoContext(ctx, "[SEARCH] index snapshot loaded", "snapshot_sequence", target.Sequence,
		"index_version", target.IndexVersion, "books", index.BookCount(), "postings", index.PostingCount(),
		"bytes", target.Bytes, "sha256", target.SHA256, "published_at", target.PublishedAt,
		"download_ms", downloaded.Sub(started).Milliseconds(), "build_ms", follower.now().Sub(downloaded).Milliseconds())
	return nil
}

func (follower *Follower) learn(target Published) bool {
	follower.mutex.Lock()
	defer follower.mutex.Unlock()
	if target.Sequence > follower.state.latest {
		follower.state.latest = target.Sequence
	}
	isNewer := target.Sequence > follower.state.loaded.Sequence
	if isNewer && follower.state.behindSince.IsZero() {
		follower.state.behindSince = follower.now()
	}
	return isNewer
}

func (follower *Follower) loadedVersion(target Published) {
	follower.mutex.Lock()
	defer follower.mutex.Unlock()
	follower.state.loaded = target
	if follower.state.latest <= target.Sequence {
		follower.state.behindSince = time.Time{}
	}
}

func (follower *Follower) download(ctx context.Context, target Published) (memindex.Snapshot, error) {
	body, err := follower.ports.Snapshots.OpenSnapshot(ctx, target.Key)
	if err != nil {
		return memindex.Snapshot{}, &updateFailure{kind: failureShared, err: fmt.Errorf("open %s: %w", target.Key, err)}
	}
	defer body.Close()
	return readVerified(body, target)
}

func readVerified(body io.Reader, target Published) (memindex.Snapshot, error) {
	digest := sha256.New()
	counted := &byteCount{}
	stream := io.TeeReader(body, io.MultiWriter(digest, counted))
	snapshot, decodeErr := memindex.Read(stream)
	if _, err := io.Copy(io.Discard, stream); err != nil {
		return memindex.Snapshot{}, &updateFailure{kind: failureShared, err: fmt.Errorf("read %s: %w", target.Key, err)}
	}
	if counted.bytes != target.Bytes || hex.EncodeToString(digest.Sum(nil)) != target.SHA256 {
		return memindex.Snapshot{}, &updateFailure{kind: failureShared, err: fmt.Errorf("%s: %w", target.Key, ErrSnapshotMismatch)}
	}
	if decodeErr != nil {
		return memindex.Snapshot{}, &updateFailure{kind: failureLocal, err: fmt.Errorf("load %s: %w", target.Key, decodeErr)}
	}
	return snapshot, nil
}

type byteCount struct {
	bytes int64
}

func (count *byteCount) Write(chunk []byte) (int, error) {
	count.bytes += int64(len(chunk))
	return len(chunk), nil
}

func (follower *Follower) finish(ctx context.Context, err error) {
	follower.mutex.Lock()
	defer follower.mutex.Unlock()
	follower.state.lastAttempt = follower.now()
	previous := follower.state.failure
	follower.state.failure = asUpdateFailure(err)
	follower.logChange(ctx, previous)
}

func (follower *Follower) logChange(ctx context.Context, previous *updateFailure) {
	current := follower.state.failure
	if current == nil {
		if previous != nil {
			slog.InfoContext(ctx, "[SEARCH] index snapshot updates work again", "serving_sequence", follower.state.loaded.Sequence)
		}
		return
	}
	if previous == nil || previous.Error() != current.Error() {
		slog.WarnContext(ctx, "[SEARCH] index snapshot update failed", "failure", current.kind,
			"serving_sequence", follower.state.loaded.Sequence, "latest_sequence", follower.state.latest, "error", current.err)
	}
}

func asUpdateFailure(err error) *updateFailure {
	if err == nil {
		return nil
	}
	var failure *updateFailure
	if errors.As(err, &failure) {
		return failure
	}
	return &updateFailure{kind: failureShared, err: err}
}

// Readiness reports whether the instance should receive searches, with what it serves and how far
// behind it is; it has the shape of a health probe.
func (follower *Follower) Readiness(context.Context) (string, error) {
	follower.mutex.Lock()
	defer follower.mutex.Unlock()
	state, now, maxLag := follower.state, follower.now(), follower.settings.MaxLag
	if state.loaded.Sequence == 0 {
		return state.describe(now), errors.New("no index snapshot loaded yet")
	}
	if stuck := now.Sub(state.lastCompleted()); stuck > maxLag {
		return state.describe(now), fmt.Errorf("the snapshot update loop has not finished an attempt for %s", stuck.Round(time.Second))
	}
	if state.isBehindForItself(now, maxLag) {
		return state.describe(now), fmt.Errorf("more than %s behind the published snapshot because of a local failure", maxLag)
	}
	return state.describe(now), nil
}

func (state followerState) lastCompleted() time.Time {
	if state.lastAttempt.IsZero() {
		return state.started
	}
	return state.lastAttempt
}

func (state followerState) isBehindForItself(now time.Time, maxLag time.Duration) bool {
	isBehind := !state.behindSince.IsZero() && now.Sub(state.behindSince) > maxLag
	return isBehind && state.failure != nil && state.failure.kind == failureLocal
}

func (state followerState) describe(now time.Time) string {
	detail := fmt.Sprintf("serving snapshot %d (index version %d), latest known %d", state.loaded.Sequence, state.loaded.IndexVersion, state.latest)
	if !state.behindSince.IsZero() {
		detail += fmt.Sprintf(", behind for %s", now.Sub(state.behindSince).Round(time.Second))
	}
	if state.failure != nil {
		detail += fmt.Sprintf(", last attempt failed (%s): %v", state.failure.kind, state.failure.err)
	}
	return detail
}
