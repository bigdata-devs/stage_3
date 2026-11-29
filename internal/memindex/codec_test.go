package memindex

import (
	"bytes"
	"compress/gzip"
	"encoding/gob"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"boogle-engine/internal/models"
)

func sampleSnapshot() Snapshot {
	return Snapshot{
		IndexVersion: 7,
		Books:        []models.BookMetadata{book(1, "Jane Austen", "en", 1813), book(2, "Herman Melville", "en", 1851)},
		Terms: []TermPostings{
			{Term: "sea", Postings: []Posting{{BookID: 1, Frequency: 1}, {BookID: 2, Frequency: 40}}},
			{Term: "whale", Postings: []Posting{{BookID: 2, Frequency: 1200}}},
		},
	}
}

func TestWriteThenReadReturnsTheSameSnapshot(t *testing.T) {
	var buffer bytes.Buffer
	if err := Write(&buffer, sampleSnapshot()); err != nil {
		t.Fatalf("Write: %v", err)
	}
	got, err := Read(&buffer)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got, sampleSnapshot()) {
		t.Fatalf("got %+v, want %+v", got, sampleSnapshot())
	}
}

func TestWriteFileThenReadFileDescribesTheSameBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.snapshot")
	written, err := WriteFile(path, sampleSnapshot())
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	snapshot, read, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	stat, _ := os.Stat(path)
	if written != read || written.Bytes != stat.Size() || len(written.SHA256) != 64 {
		t.Fatalf("written %+v, read %+v, file size %d", written, read, stat.Size())
	}
	if snapshot.PostingCount() != 3 {
		t.Fatalf("read %d postings, want 3", snapshot.PostingCount())
	}
}

func TestWriteFileLeavesNoTemporaryFile(t *testing.T) {
	folder := t.TempDir()
	if _, err := WriteFile(filepath.Join(folder, "index.snapshot"), sampleSnapshot()); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	entries, _ := os.ReadDir(folder)
	if len(entries) != 1 {
		t.Fatalf("folder holds %d entries, want only the snapshot", len(entries))
	}
}

func TestReadRefusesAnotherFormatVersion(t *testing.T) {
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	encoder := gob.NewEncoder(compressed)
	if err := encoder.Encode(fileHeader{Magic: fileMagic, Format: FormatVersion + 1}); err != nil {
		t.Fatal(err)
	}
	if err := encoder.Encode(sampleSnapshot()); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(&buffer); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("expected ErrUnsupportedFormat, got %v", err)
	}
}

func TestReadRefusesAFileThatIsNotASnapshot(t *testing.T) {
	if _, err := Read(bytes.NewReader([]byte("not a snapshot"))); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("expected ErrUnsupportedFormat, got %v", err)
	}
}

func TestReadRefusesADamagedFile(t *testing.T) {
	var buffer bytes.Buffer
	if err := Write(&buffer, sampleSnapshot()); err != nil {
		t.Fatalf("Write: %v", err)
	}
	damaged := buffer.Bytes()
	damaged[len(damaged)-6] ^= 0xFF
	if _, err := Read(bytes.NewReader(damaged)); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("expected ErrUnsupportedFormat, got %v", err)
	}
}
