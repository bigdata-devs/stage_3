package corpus

import (
	"context"

	"boogle-engine/internal/models"
)

// TextSource downloads the raw plain-text file of a book. Errors wrap models.ErrBookUnavailable
// when the book can never be served and models.ErrTransient when a retry may succeed.
type TextSource interface {
	FetchText(ctx context.Context, bookID models.BookID) (string, error)
}

// Mirror is the local copy of the corpus files, laid out like the Gutenberg cache.
// Read reports found=false, without error, when the book is not in the mirror.
type Mirror interface {
	Read(bookID models.BookID) (content []byte, found bool, err error)
	Write(bookID models.BookID, content []byte) error
}
