package corpus

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"boogle-engine/internal/models"
)

// Set names one of the three groups of books the corpus is split into.
type Set string

// The corpus sets, in the order they appear in a manifest.
const (
	SetSmoke  Set = "smoke"
	SetBase   Set = "base"
	SetUpdate Set = "update"
)

// ErrInvalidManifest marks a manifest that cannot be read or breaks a manifest rule.
var ErrInvalidManifest = errors.New("invalid manifest")

var manifestHeader = []string{"set", "book_id", "bytes", "sha256"}

// Entry is one book of the corpus: its set, its Gutenberg ID, its size and the SHA-256 of the
// exact bytes served for it.
type Entry struct {
	Set    Set
	BookID models.BookID
	Bytes  int64
	SHA256 string
}

// Manifest is the frozen list of corpus books, in selection order.
type Manifest []Entry

// NewEntry describes a downloaded book file.
func NewEntry(set Set, bookID models.BookID, content []byte) Entry {
	return Entry{Set: set, BookID: bookID, Bytes: int64(len(content)), SHA256: Checksum(content)}
}

// Checksum returns the lowercase hexadecimal SHA-256 of content.
func Checksum(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

// Matches reports whether content is exactly the file this entry describes.
func (entry Entry) Matches(content []byte) bool {
	return int64(len(content)) == entry.Bytes && Checksum(content) == entry.SHA256
}

// BookIDs returns the IDs of the entries that belong to set, in manifest order.
func (manifest Manifest) BookIDs(set Set) []models.BookID {
	bookIDs := []models.BookID{}
	for _, entry := range manifest {
		if entry.Set == set {
			bookIDs = append(bookIDs, entry.BookID)
		}
	}
	return bookIDs
}

// WriteManifest writes the manifest as CSV with the header set,book_id,bytes,sha256.
func WriteManifest(writer io.Writer, manifest Manifest) error {
	csvWriter := csv.NewWriter(writer)
	if err := csvWriter.Write(manifestHeader); err != nil {
		return err
	}
	for _, entry := range manifest {
		record := []string{string(entry.Set), entry.BookID.String(), strconv.FormatInt(entry.Bytes, 10), entry.SHA256}
		if err := csvWriter.Write(record); err != nil {
			return err
		}
	}
	csvWriter.Flush()
	return csvWriter.Error()
}

// ReadManifest parses a manifest written by WriteManifest and checks that every row is valid and
// that no book appears twice.
func ReadManifest(reader io.Reader) (Manifest, error) {
	records, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidManifest, err)
	}
	if len(records) == 0 || !slices.Equal(records[0], manifestHeader) {
		return nil, fmt.Errorf("%w: the first row must be %v", ErrInvalidManifest, manifestHeader)
	}
	return parseEntries(records[1:])
}

func parseEntries(records [][]string) (Manifest, error) {
	manifest := make(Manifest, 0, len(records))
	seen := map[models.BookID]bool{}
	for index, record := range records {
		entry, err := parseEntry(record)
		if err != nil {
			return nil, fmt.Errorf("%w: row %d: %w", ErrInvalidManifest, index+2, err)
		}
		if seen[entry.BookID] {
			return nil, fmt.Errorf("%w: book %d appears twice", ErrInvalidManifest, entry.BookID)
		}
		seen[entry.BookID] = true
		manifest = append(manifest, entry)
	}
	return manifest, nil
}

func parseEntry(record []string) (Entry, error) {
	set := Set(record[0])
	if !isKnownSet(set) {
		return Entry{}, fmt.Errorf("unknown set %q", record[0])
	}
	bookID, err := models.ParseBookID(record[1])
	if err != nil {
		return Entry{}, err
	}
	size, err := strconv.ParseInt(record[2], 10, 64)
	if err != nil || size <= 0 {
		return Entry{}, fmt.Errorf("bytes %q is not a positive integer", record[2])
	}
	if !isSHA256(record[3]) {
		return Entry{}, fmt.Errorf("sha256 %q is not 64 lowercase hexadecimal characters", record[3])
	}
	return Entry{Set: set, BookID: bookID, Bytes: size, SHA256: record[3]}, nil
}

func isKnownSet(set Set) bool {
	return set == SetSmoke || set == SetBase || set == SetUpdate
}

func isSHA256(text string) bool {
	decoded, err := hex.DecodeString(text)
	return err == nil && len(decoded) == sha256.Size && hex.EncodeToString(decoded) == text
}
