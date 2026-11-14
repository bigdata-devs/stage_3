package corpus

import (
	"cmp"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"boogle-engine/internal/models"
)

// DefaultCatalogURL is the public-domain machine-readable catalog of Project Gutenberg.
const DefaultCatalogURL = "https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv"

const (
	catalogIDColumn   = "Text#"
	catalogTypeColumn = "Type"
	catalogTextType   = "Text"
)

// ErrInvalidCatalog marks a catalog file without the expected columns.
var ErrInvalidCatalog = errors.New("invalid catalog")

// ReadTextBookIDs returns, in ascending order, the IDs of every catalog row whose Type is Text.
func ReadTextBookIDs(reader io.Reader) ([]models.BookID, error) {
	csvReader := csv.NewReader(reader)
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidCatalog, err)
	}
	idColumn, typeColumn := slices.Index(header, catalogIDColumn), slices.Index(header, catalogTypeColumn)
	if idColumn < 0 || typeColumn < 0 {
		return nil, fmt.Errorf("%w: missing %q or %q column", ErrInvalidCatalog, catalogIDColumn, catalogTypeColumn)
	}
	return collectTextBookIDs(csvReader, idColumn, typeColumn)
}

func collectTextBookIDs(csvReader *csv.Reader, idColumn int, typeColumn int) ([]models.BookID, error) {
	bookIDs := []models.BookID{}
	for {
		record, err := csvReader.Read()
		if errors.Is(err, io.EOF) {
			slices.Sort(bookIDs)
			return bookIDs, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidCatalog, err)
		}
		if record[typeColumn] != catalogTextType {
			continue
		}
		bookID, err := models.ParseBookID(record[idColumn])
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidCatalog, err)
		}
		bookIDs = append(bookIDs, bookID)
	}
}

// RankCandidates returns the candidates minus the excluded IDs, ordered by the SHA-256 of
// "boogle-corpus:<seed>:<id>" and then by ID. The order depends only on the seed and the IDs, so
// anyone can reproduce it with any SHA-256 tool.
func RankCandidates(candidates []models.BookID, excluded []models.BookID, seed uint64) []models.BookID {
	keys := map[models.BookID]string{}
	ranked := []models.BookID{}
	for _, bookID := range candidates {
		if slices.Contains(excluded, bookID) || keys[bookID] != "" {
			continue
		}
		keys[bookID] = rankKey(seed, bookID)
		ranked = append(ranked, bookID)
	}
	slices.SortFunc(ranked, func(left, right models.BookID) int {
		return cmp.Or(strings.Compare(keys[left], keys[right]), cmp.Compare(left, right))
	})
	return ranked
}

func rankKey(seed uint64, bookID models.BookID) string {
	digest := sha256.Sum256([]byte("boogle-corpus:" + strconv.FormatUint(seed, 10) + ":" + bookID.String()))
	return hex.EncodeToString(digest[:])
}
