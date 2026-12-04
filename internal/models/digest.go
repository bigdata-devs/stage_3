package models

import (
	"crypto/sha256"
	"encoding/hex"
)

// BookDigest is the SHA-256, in hexadecimal, of the header and of the body of a book: what a
// stored copy must match to count as intact (DECISIONS.md #28).
type BookDigest struct {
	Header string `json:"header_sha256"`
	Body   string `json:"body_sha256"`
}

// DigestOf returns the digest of book.
func DigestOf(book Book) BookDigest {
	return BookDigest{Header: hexSHA256(book.Header), Body: hexSHA256(book.Body)}
}

func hexSHA256(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}
