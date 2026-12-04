package objectstore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"boogle-engine/internal/models"
)

var ErrChecksumMismatch = fmt.Errorf("%w: it does not match its completion marker", models.ErrBookCorrupt)

type partDigest struct {
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

type completionMarker struct {
	BookID models.BookID `json:"book_id"`
	Header partDigest    `json:"header"`
	Body   partDigest    `json:"body"`
}

func markerFor(book models.Book) completionMarker {
	return completionMarker{BookID: book.ID, Header: digestOf(book.Header), Body: digestOf(book.Body)}
}

func digestOf(content string) partDigest {
	sum := sha256.Sum256([]byte(content))
	return partDigest{SHA256: hex.EncodeToString(sum[:]), Bytes: len(content)}
}

func (marker completionMarker) encode() ([]byte, error) {
	encoded, err := json.Marshal(marker)
	if err != nil {
		return nil, fmt.Errorf("encode completion marker of book %d: %w", marker.BookID, err)
	}
	return encoded, nil
}

func decodeMarker(bookID models.BookID, encoded []byte) (completionMarker, error) {
	var marker completionMarker
	if err := json.Unmarshal(encoded, &marker); err != nil {
		return completionMarker{}, fmt.Errorf("decode completion marker of book %d: %w", bookID, err)
	}
	return marker, nil
}

func (marker completionMarker) verify(book models.Book) error {
	if digestOf(book.Header) != marker.Header || digestOf(book.Body) != marker.Body {
		return fmt.Errorf("%w: %w: book %d", models.ErrPermanent, ErrChecksumMismatch, book.ID)
	}
	return nil
}
