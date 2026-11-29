package indexpublisher

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"boogle-engine/internal/memindex"
	"boogle-engine/internal/models"
)

var exportClock = time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)

type fakeExporter struct {
	snapshot memindex.Snapshot
	err      error
	calls    int
}

func (exporter *fakeExporter) ExportPublishedSnapshot(context.Context) (memindex.Snapshot, error) {
	exporter.calls++
	return exporter.snapshot, exporter.err
}

type fakeStore struct {
	objects   map[string][]byte
	deleted   []string
	corrupted bool
}

func (store *fakeStore) PutSnapshot(_ context.Context, key string, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	store.objects[key] = content
	return nil
}

func (store *fakeStore) OpenSnapshot(_ context.Context, key string) (io.ReadCloser, error) {
	content, found := store.objects[key]
	if !found {
		return nil, errors.New("no such key")
	}
	if store.corrupted {
		content = append([]byte("x"), content...)
	}
	return io.NopCloser(bytes.NewReader(content)), nil
}

func (store *fakeStore) DeleteSnapshot(_ context.Context, key string) error {
	delete(store.objects, key)
	store.deleted = append(store.deleted, key)
	return nil
}

type fakePointer struct {
	current     Published
	refuseMoves bool
}

func (pointer *fakePointer) PublishedSnapshot(context.Context) (Published, error) {
	return pointer.current, nil
}

func (pointer *fakePointer) AdvanceSnapshot(_ context.Context, fromSequence int, next Published) (bool, error) {
	if pointer.refuseMoves || pointer.current.Sequence != fromSequence {
		return false, nil
	}
	pointer.current = next
	return true, nil
}

type fakeClock struct{}

func (fakeClock) ServerTime(context.Context) (time.Time, error) {
	return exportClock, nil
}

type fixture struct {
	exporter  *fakeExporter
	store     *fakeStore
	pointer   *fakePointer
	workDir   string
	publisher Publisher
}

func newFixture(t *testing.T, current Published) fixture {
	t.Helper()
	snapshot := memindex.Snapshot{
		IndexVersion: 2,
		Books:        []models.BookMetadata{{BookID: 84, Title: "Frankenstein"}, {BookID: 2701, Title: "Moby Dick"}},
		Terms:        []memindex.TermPostings{{Term: "whale", Postings: []memindex.Posting{{BookID: 84, Frequency: 1}, {BookID: 2701, Frequency: 900}}}},
	}
	fixture := fixture{
		exporter: &fakeExporter{snapshot: snapshot},
		store:    &fakeStore{objects: map[string][]byte{"index/snapshots/2.snapshot": []byte("2"), "index/snapshots/3.snapshot": []byte("3")}},
		pointer:  &fakePointer{current: current},
		workDir:  t.TempDir(),
	}
	publisher, err := NewPublisher(fixture.exporter, fixture.store, fixture.pointer, fakeClock{}, fixture.workDir)
	if err != nil {
		t.Fatalf("NewPublisher: %v", err)
	}
	fixture.publisher = publisher
	return fixture
}

func atThree() Published {
	return Published{Sequence: 3, Key: SnapshotKey(3), PreviousKey: SnapshotKey(2)}
}

func TestPublishUploadsReadsBackAndAdvancesThePointer(t *testing.T) {
	fixture := newFixture(t, atThree())

	published, err := fixture.publisher.Publish(context.Background(), 4)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if published != fixture.pointer.current {
		t.Fatalf("returned %+v, pointer names %+v", published, fixture.pointer.current)
	}
	digest := sha256.Sum256(fixture.store.objects[SnapshotKey(4)])
	want := Published{Sequence: 4, Key: SnapshotKey(4), SHA256: hex.EncodeToString(digest[:]), Bytes: int64(len(fixture.store.objects[SnapshotKey(4)])),
		IndexVersion: 2, Books: 2, Postings: 2, ExportedFrom: exportClock, PreviousKey: SnapshotKey(3)}
	if published != want {
		t.Fatalf("published %+v, want %+v", published, want)
	}
}

func TestPublishKeepsTheCurrentAndPreviousSnapshotsOnly(t *testing.T) {
	fixture := newFixture(t, atThree())
	if _, err := fixture.publisher.Publish(context.Background(), 4); err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if _, kept := fixture.store.objects[SnapshotKey(3)]; !kept {
		t.Fatal("snapshot 3 is now the previous one and must be kept")
	}
	if _, kept := fixture.store.objects[SnapshotKey(2)]; kept {
		t.Fatal("snapshot 2 is older than the previous one and must be deleted")
	}
	entries, _ := os.ReadDir(fixture.workDir)
	if len(entries) != 0 {
		t.Fatalf("the work folder keeps %d files, want none", len(entries))
	}
}

func TestPublishChangesNothingWhenThePointerIsAlreadyThere(t *testing.T) {
	fixture := newFixture(t, atThree())
	for _, sequence := range []int{2, 3} {
		published, err := fixture.publisher.Publish(context.Background(), sequence)
		if err != nil || published != atThree() {
			t.Fatalf("Publish(%d) = %+v, %v; want the current snapshot and no error", sequence, published, err)
		}
	}
	if fixture.exporter.calls != 0 || len(fixture.store.deleted) != 0 {
		t.Fatalf("exported %d times and deleted %v, want nothing", fixture.exporter.calls, fixture.store.deleted)
	}
}

func TestPublishLeavesThePointerWhenTheReadBackDiffers(t *testing.T) {
	fixture := newFixture(t, atThree())
	fixture.store.corrupted = true

	_, err := fixture.publisher.Publish(context.Background(), 4)
	if !errors.Is(err, ErrUploadMismatch) {
		t.Fatalf("expected ErrUploadMismatch, got %v", err)
	}
	if fixture.pointer.current != atThree() {
		t.Fatalf("the pointer moved to %+v", fixture.pointer.current)
	}
}

func TestPublishDiscardsItsUploadWhenThePointerMoved(t *testing.T) {
	fixture := newFixture(t, atThree())
	fixture.pointer.refuseMoves = true

	_, err := fixture.publisher.Publish(context.Background(), 4)
	if !errors.Is(err, ErrPointerMoved) {
		t.Fatalf("expected ErrPointerMoved, got %v", err)
	}
	if _, kept := fixture.store.objects[SnapshotKey(4)]; kept {
		t.Fatal("the upload of a publication that lost the race must be deleted")
	}
	if _, kept := fixture.store.objects[SnapshotKey(2)]; !kept {
		t.Fatal("nothing published, so no older snapshot may be deleted")
	}
}

func TestPublishMovesNothingWhenTheExportFails(t *testing.T) {
	fixture := newFixture(t, atThree())
	fixture.exporter.err = errors.New("datamart down")

	if _, err := fixture.publisher.Publish(context.Background(), 4); err == nil {
		t.Fatal("expected an error")
	}
	if fixture.pointer.current != atThree() || len(fixture.store.objects) != 2 {
		t.Fatalf("pointer %+v and %d objects, want both unchanged", fixture.pointer.current, len(fixture.store.objects))
	}
}

func TestFirstPublicationStartsFromAnEmptyPointer(t *testing.T) {
	fixture := newFixture(t, Published{})

	published, err := fixture.publisher.Publish(context.Background(), 1)
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if published.Sequence != 1 || published.PreviousKey != "" || len(fixture.store.deleted) != 0 {
		t.Fatalf("published %+v and deleted %v", published, fixture.store.deleted)
	}
}

func TestPublishTaskPublishesTheSequenceItCarries(t *testing.T) {
	fixture := newFixture(t, atThree())
	if err := fixture.publisher.PublishTask(context.Background(), 4); err != nil {
		t.Fatalf("PublishTask: %v", err)
	}
	if fixture.pointer.current.Sequence != 4 {
		t.Fatalf("pointer at %d, want 4", fixture.pointer.current.Sequence)
	}
}

func TestNewPublisherNeedsEveryPort(t *testing.T) {
	if _, err := NewPublisher(nil, &fakeStore{}, &fakePointer{}, fakeClock{}, t.TempDir()); !errors.Is(err, ErrMissingPort) {
		t.Fatalf("expected ErrMissingPort, got %v", err)
	}
	if _, err := NewPublisher(&fakeExporter{}, &fakeStore{}, &fakePointer{}, fakeClock{}, ""); !errors.Is(err, ErrMissingPort) {
		t.Fatalf("expected ErrMissingPort without a work folder, got %v", err)
	}
}
