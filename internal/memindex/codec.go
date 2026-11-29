package memindex

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// FormatVersion is the snapshot file format this code writes and reads. A file written in another
// format is refused with ErrUnsupportedFormat instead of being misread.
const FormatVersion = 1

const fileMagic = "boogle-index-snapshot"

// ErrUnsupportedFormat means a file is not an index snapshot, is damaged, or was written in another
// format version.
var ErrUnsupportedFormat = errors.New("unsupported index snapshot file")

type fileHeader struct {
	Magic  string
	Format int
}

// FileInfo describes a snapshot file: its size and the SHA-256 of its bytes.
type FileInfo struct {
	Bytes  int64
	SHA256 string
}

// Write encodes a snapshot as gob inside a gzip stream at its fastest level, after a header that
// names the format. The fastest level writes about three times faster than the default for a file
// about a fifth larger, and publication time counts towards index freshness (DECISIONS.md #25).
func Write(writer io.Writer, snapshot Snapshot) error {
	compressed, err := gzip.NewWriterLevel(writer, gzip.BestSpeed)
	if err != nil {
		return fmt.Errorf("start compressing the snapshot: %w", err)
	}
	encoder := gob.NewEncoder(compressed)
	if err := encoder.Encode(fileHeader{Magic: fileMagic, Format: FormatVersion}); err != nil {
		return fmt.Errorf("encode the snapshot header: %w", err)
	}
	if err := encoder.Encode(snapshot); err != nil {
		return fmt.Errorf("encode the snapshot: %w", err)
	}
	if err := compressed.Close(); err != nil {
		return fmt.Errorf("compress the snapshot: %w", err)
	}
	return nil
}

// Read decodes a snapshot written by Write. It reads the gzip stream to its end, so a damaged file
// fails its checksum instead of loading.
func Read(reader io.Reader) (Snapshot, error) {
	compressed, err := gzip.NewReader(reader)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: %v", ErrUnsupportedFormat, err)
	}
	defer compressed.Close()
	decoder := gob.NewDecoder(compressed)
	if err := readHeader(decoder); err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	if err := decoder.Decode(&snapshot); err != nil {
		return Snapshot{}, fmt.Errorf("%w: decode the snapshot: %v", ErrUnsupportedFormat, err)
	}
	if _, err := io.Copy(io.Discard, compressed); err != nil {
		return Snapshot{}, fmt.Errorf("%w: %v", ErrUnsupportedFormat, err)
	}
	return snapshot, nil
}

func readHeader(decoder *gob.Decoder) error {
	var header fileHeader
	if err := decoder.Decode(&header); err != nil {
		return fmt.Errorf("%w: read the header: %v", ErrUnsupportedFormat, err)
	}
	if header.Magic != fileMagic || header.Format != FormatVersion {
		return fmt.Errorf("%w: the file says %q format %d, this code reads %q format %d",
			ErrUnsupportedFormat, header.Magic, header.Format, fileMagic, FormatVersion)
	}
	return nil
}

// WriteFile writes a snapshot to path through a temporary file in the same folder that is renamed
// at the end, so a reader never finds half a file.
func WriteFile(path string, snapshot Snapshot) (FileInfo, error) {
	temporary, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return FileInfo{}, fmt.Errorf("create the snapshot file: %w", err)
	}
	defer os.Remove(temporary.Name())
	info, err := writeAndClose(temporary, snapshot)
	if err != nil {
		return FileInfo{}, err
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return FileInfo{}, fmt.Errorf("move the snapshot file into place: %w", err)
	}
	return info, nil
}

func writeAndClose(file *os.File, snapshot Snapshot) (FileInfo, error) {
	digest := sha256.New()
	counter := &byteCounter{}
	writeErr := Write(io.MultiWriter(file, digest, counter), snapshot)
	closeErr := file.Close()
	if writeErr != nil {
		return FileInfo{}, writeErr
	}
	if closeErr != nil {
		return FileInfo{}, fmt.Errorf("close the snapshot file: %w", closeErr)
	}
	return FileInfo{Bytes: counter.bytes, SHA256: hex.EncodeToString(digest.Sum(nil))}, nil
}

// ReadFile reads a snapshot file and describes it.
func ReadFile(path string) (Snapshot, FileInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return Snapshot{}, FileInfo{}, fmt.Errorf("open the snapshot file: %w", err)
	}
	defer file.Close()
	digest := sha256.New()
	counter := &byteCounter{}
	tee := io.TeeReader(file, io.MultiWriter(digest, counter))
	snapshot, err := Read(tee)
	if err != nil {
		return Snapshot{}, FileInfo{}, fmt.Errorf("read %s: %w", path, err)
	}
	if _, err := io.Copy(io.Discard, tee); err != nil {
		return Snapshot{}, FileInfo{}, fmt.Errorf("read %s: %w", path, err)
	}
	return snapshot, FileInfo{Bytes: counter.bytes, SHA256: hex.EncodeToString(digest.Sum(nil))}, nil
}

type byteCounter struct {
	bytes int64
}

func (counter *byteCounter) Write(chunk []byte) (int, error) {
	counter.bytes += int64(len(chunk))
	return len(chunk), nil
}
