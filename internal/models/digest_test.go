package models

import "testing"

func TestDigestOfHashesHeaderAndBodyApart(t *testing.T) {
	digest := DigestOf(Book{ID: 1, Header: "Title: Moby Dick", Body: ""})

	if digest.Body != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("body digest = %s, want the SHA-256 of the empty string", digest.Body)
	}
	if digest.Header == digest.Body || len(digest.Header) != 64 {
		t.Fatalf("header digest = %q, want the 64 hex digits of its own SHA-256", digest.Header)
	}
}
