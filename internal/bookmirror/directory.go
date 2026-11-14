package bookmirror

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"boogle-engine/internal/corpus"
	"boogle-engine/internal/models"
)

var _ corpus.Mirror = Directory{}

// Directory is a corpus mirror on disk with the URL layout of the Gutenberg cache,
// <root>/<id>/pg<id>.txt, so that serving the root folder over HTTP stands in for the
// Gutenberg base URL that the crawler downloads from.
type Directory struct {
	root string
}

// NewDirectory opens the mirror rooted at root, creating the folder when it does not exist.
func NewDirectory(root string) (Directory, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Directory{}, fmt.Errorf("create mirror folder %s: %w", root, err)
	}
	return Directory{root: root}, nil
}

// Path returns the file that holds a book.
func (directory Directory) Path(bookID models.BookID) string {
	return filepath.Join(directory.root, bookID.String(), "pg"+bookID.String()+".txt")
}

// Read returns the stored file of a book, or found=false when the mirror does not hold it.
func (directory Directory) Read(bookID models.BookID) ([]byte, bool, error) {
	content, err := os.ReadFile(directory.Path(bookID))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return content, true, nil
}

// Write stores the file of a book atomically: readers see the old file or the new one, never a
// partial write.
func (directory Directory) Write(bookID models.BookID, content []byte) error {
	path := directory.Path(bookID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporaryFile, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	if err := writeAndClose(temporaryFile, content); err != nil {
		os.Remove(temporaryFile.Name())
		return err
	}
	if err := os.Rename(temporaryFile.Name(), path); err != nil {
		os.Remove(temporaryFile.Name())
		return err
	}
	return nil
}

// Handler serves the book files with GET and HEAD, answers GET /healthz with 200 for readiness
// checks, and refuses directory listings.
func (directory Directory) Handler() http.Handler {
	files := http.FileServer(http.Dir(directory.root))
	router := http.NewServeMux()
	router.HandleFunc("GET /healthz", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	})
	router.HandleFunc("GET /", func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/") {
			http.NotFound(writer, request)
			return
		}
		files.ServeHTTP(writer, request)
	})
	return router
}

func writeAndClose(file *os.File, content []byte) error {
	if _, err := file.Write(content); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
