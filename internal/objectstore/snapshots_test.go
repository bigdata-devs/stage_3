package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func freshSnapshotKey() string {
	return fmt.Sprintf("index/snapshots/test-%d.snapshot", nextTestBookID.Add(1))
}

func TestSnapshotIsUploadedReadBackAndDeleted(t *testing.T) {
	store := liveStore(t)
	key := freshSnapshotKey()
	path := filepath.Join(t.TempDir(), "upload.snapshot")
	content := []byte("a snapshot file, written by Design A's publish task")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := store.PutSnapshot(context.Background(), key, path); err != nil {
		t.Fatalf("PutSnapshot: %v", err)
	}
	reader, err := store.OpenSnapshot(context.Background(), key)
	if err != nil {
		t.Fatalf("OpenSnapshot: %v", err)
	}
	read, err := io.ReadAll(reader)
	reader.Close()
	if err != nil || string(read) != string(content) {
		t.Fatalf("read back %q, %v; want %q", read, err, content)
	}
	if err := store.DeleteSnapshot(context.Background(), key); err != nil {
		t.Fatalf("DeleteSnapshot: %v", err)
	}
	if _, err := store.OpenSnapshot(context.Background(), key); !errors.Is(err, ErrSnapshotNotFound) {
		t.Fatalf("OpenSnapshot after delete = %v, want ErrSnapshotNotFound", err)
	}
}

func TestDeletingAMissingSnapshotIsNotAnError(t *testing.T) {
	store := liveStore(t)
	if err := store.DeleteSnapshot(context.Background(), freshSnapshotKey()); err != nil {
		t.Fatalf("DeleteSnapshot of a missing key: %v", err)
	}
}

func TestSnapshotsAreNotListedAsBooks(t *testing.T) {
	store := liveStore(t)
	key := freshSnapshotKey()
	path := filepath.Join(t.TempDir(), "upload.snapshot")
	if err := os.WriteFile(path, []byte("snapshot"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := store.ListBookIDs(context.Background())
	if err != nil {
		t.Fatalf("ListBookIDs: %v", err)
	}
	if err := store.PutSnapshot(context.Background(), key, path); err != nil {
		t.Fatalf("PutSnapshot: %v", err)
	}
	t.Cleanup(func() { _ = store.DeleteSnapshot(context.Background(), key) })
	after, err := store.ListBookIDs(context.Background())
	if err != nil || !slices.Equal(before, after) {
		t.Fatalf("books listed before %d, after %d (%v); a snapshot must not add a book", len(before), len(after), err)
	}
}
