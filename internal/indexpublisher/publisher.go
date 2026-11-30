package indexpublisher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
)

const snapshotPrefix = "index/snapshots/"

var (
	// ErrMissingPort means a publisher or a scheduler was built without one of its ports, or a
	// publisher without its work folder.
	ErrMissingPort = errors.New("index publisher needs every port it uses, and a publisher a work folder")
	// ErrUploadMismatch means the snapshot read back from the object store is not the one written.
	ErrUploadMismatch = errors.New("the uploaded snapshot does not match the written one")
	// ErrPointerMoved means another publisher moved the pointer while this one was uploading; the
	// task is retried, and then finds the pointer at or past its sequence or publishes on top.
	ErrPointerMoved = errors.New("the snapshot pointer moved during the publication")
)

// Publisher runs publish tasks.
type Publisher struct {
	exporter Exporter
	store    SnapshotStore
	pointer  Pointer
	clock    Clock
	workDir  string
}

type exportedFile struct {
	path      string
	published Published
}

// NewPublisher builds a publisher that writes its temporary files in workDir.
func NewPublisher(exporter Exporter, store SnapshotStore, pointer Pointer, clock Clock, workDir string) (Publisher, error) {
	if exporter == nil || store == nil || pointer == nil || clock == nil || workDir == "" {
		return Publisher{}, ErrMissingPort
	}
	return Publisher{exporter: exporter, store: store, pointer: pointer, clock: clock, workDir: workDir}, nil
}

// SnapshotKey names the object of one snapshot sequence in the object store.
func SnapshotKey(sequence int) string {
	return snapshotPrefix + strconv.Itoa(sequence) + ".snapshot"
}

// PublishTask is the task handler of KindPublish: its task names the snapshot sequence to publish.
func (publisher Publisher) PublishTask(ctx context.Context, sequence models.BookID) error {
	_, err := publisher.Publish(ctx, int(sequence))
	return err
}

// Publish makes sequence the published snapshot, unless the pointer already names it or a later
// one, in which case it changes nothing and returns what the pointer names.
func (publisher Publisher) Publish(ctx context.Context, sequence int) (Published, error) {
	current, err := publisher.pointer.PublishedSnapshot(ctx)
	if err != nil {
		return Published{}, fmt.Errorf("read the snapshot pointer: %w", err)
	}
	if current.Sequence >= sequence {
		slog.InfoContext(ctx, "[PUBLISH] snapshot already published", "published_sequence", current.Sequence)
		return current, nil
	}
	exported, err := publisher.export(ctx, sequence)
	if err != nil {
		return Published{}, err
	}
	defer os.Remove(exported.path)
	if err := publisher.upload(ctx, exported); err != nil {
		return Published{}, err
	}
	return publisher.advance(ctx, current, exported.published)
}

func (publisher Publisher) export(ctx context.Context, sequence int) (exportedFile, error) {
	exportedFrom, err := publisher.clock.ServerTime(ctx)
	if err != nil {
		return exportedFile{}, fmt.Errorf("read the store time before exporting: %w", err)
	}
	started := time.Now()
	snapshot, err := publisher.exporter.ExportPublishedSnapshot(ctx)
	if err != nil {
		return exportedFile{}, fmt.Errorf("export the published index: %w", err)
	}
	readTime := time.Since(started)
	path := filepath.Join(publisher.workDir, "publish-"+strconv.Itoa(sequence)+".snapshot")
	info, err := memindex.WriteFile(path, snapshot)
	if err != nil {
		return exportedFile{}, err
	}
	slog.InfoContext(ctx, "[PUBLISH] snapshot exported", "index_version", snapshot.IndexVersion, "books", len(snapshot.Books),
		"postings", snapshot.PostingCount(), "bytes", info.Bytes, "read_ms", readTime.Milliseconds(),
		"write_ms", (time.Since(started) - readTime).Milliseconds())
	return exportedFile{path: path, published: describe(sequence, snapshot, info, exportedFrom)}, nil
}

func describe(sequence int, snapshot memindex.Snapshot, info memindex.FileInfo, exportedFrom time.Time) Published {
	return Published{
		Sequence: sequence, Key: SnapshotKey(sequence), SHA256: info.SHA256, Bytes: info.Bytes,
		IndexVersion: snapshot.IndexVersion, Books: len(snapshot.Books), Postings: snapshot.PostingCount(),
		ExportedFrom: exportedFrom,
	}
}

func (publisher Publisher) upload(ctx context.Context, exported exportedFile) error {
	started := time.Now()
	if err := publisher.store.PutSnapshot(ctx, exported.published.Key, exported.path); err != nil {
		return fmt.Errorf("upload snapshot %d: %w", exported.published.Sequence, err)
	}
	if err := publisher.verify(ctx, exported.published); err != nil {
		return err
	}
	slog.InfoContext(ctx, "[PUBLISH] snapshot uploaded and read back", "key", exported.published.Key,
		"sha256", exported.published.SHA256, "upload_ms", time.Since(started).Milliseconds())
	return nil
}

func (publisher Publisher) verify(ctx context.Context, published Published) error {
	reader, err := publisher.store.OpenSnapshot(ctx, published.Key)
	if err != nil {
		return fmt.Errorf("read back snapshot %d: %w", published.Sequence, err)
	}
	defer reader.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, reader); err != nil {
		return fmt.Errorf("read back snapshot %d: %w", published.Sequence, err)
	}
	if hex.EncodeToString(digest.Sum(nil)) != published.SHA256 {
		return fmt.Errorf("%w: snapshot %d at %s", ErrUploadMismatch, published.Sequence, published.Key)
	}
	return nil
}

func (publisher Publisher) advance(ctx context.Context, current Published, next Published) (Published, error) {
	next.PreviousKey = current.Key
	moved, err := publisher.pointer.AdvanceSnapshot(ctx, current.Sequence, next)
	if err != nil {
		return Published{}, fmt.Errorf("advance the snapshot pointer to %d: %w", next.Sequence, err)
	}
	if !moved {
		publisher.discard(ctx, next.Key)
		return Published{}, fmt.Errorf("%w: it no longer names snapshot %d", ErrPointerMoved, current.Sequence)
	}
	publisher.discard(ctx, current.PreviousKey)
	slog.InfoContext(ctx, "[PUBLISH] snapshot published", "published_sequence", next.Sequence, "previous_sequence", current.Sequence,
		"index_version", next.IndexVersion, "books", next.Books, "key", next.Key, "sha256", next.SHA256)
	return next, nil
}

func (publisher Publisher) discard(ctx context.Context, key string) {
	if key == "" {
		return
	}
	if err := publisher.store.DeleteSnapshot(ctx, key); err != nil {
		slog.WarnContext(ctx, "[PUBLISH] could not delete an old snapshot", "key", key, "error", err)
	}
}
