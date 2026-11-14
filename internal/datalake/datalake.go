package datalake

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"boogle-engine/internal/models"
)

const DefaultBatchSize = 1000

const (
	headerFileSuffix     = "_header.txt"
	bodyFileSuffix       = "_body.txt"
	directoryPermissions = 0o755
)

type Datalake struct {
	root      string
	batchSize int
}

type bookFiles struct {
	directory  string
	headerPath string
	bodyPath   string
}

func New(root string, batchSize int) (Datalake, error) {
	if batchSize < 1 {
		return Datalake{}, fmt.Errorf("batch size must be a positive integer, got %d", batchSize)
	}
	return Datalake{root: root, batchSize: batchSize}, nil
}

func (lake Datalake) BookDirectory(bookID models.BookID) string {
	lowerBound := (int(bookID) / lake.batchSize) * lake.batchSize
	upperBound := lowerBound + lake.batchSize - 1
	batchFolder := fmt.Sprintf("batch_%d_%d", lowerBound, upperBound)
	return filepath.Join(lake.root, batchFolder, bookID.String())
}

func (lake Datalake) Store(ctx context.Context, book models.Book) (models.StoredBook, error) {
	if err := ctx.Err(); err != nil {
		return models.StoredBook{}, err
	}
	files := lake.filesOf(book.ID)
	if err := os.MkdirAll(files.directory, directoryPermissions); err != nil {
		return models.StoredBook{}, fmt.Errorf("create folder of book %d: %w", book.ID, err)
	}
	if err := writeFileAtomically(files.bodyPath, book.Body); err != nil {
		return models.StoredBook{}, err
	}
	if err := writeFileAtomically(files.headerPath, book.Header); err != nil {
		return models.StoredBook{}, err
	}
	return storedBook(book.ID, files), nil
}

func (lake Datalake) Locate(_ context.Context, bookID models.BookID) (models.StoredBook, error) {
	files := lake.filesOf(bookID)
	if isRegularFile(files.headerPath) && isRegularFile(files.bodyPath) {
		return storedBook(bookID, files), nil
	}
	return models.StoredBook{}, fmt.Errorf("%w: book %d in %s", models.ErrBookNotFound, bookID, files.directory)
}

func (lake Datalake) ReadBook(ctx context.Context, bookID models.BookID) (models.Book, error) {
	if _, err := lake.Locate(ctx, bookID); err != nil {
		return models.Book{}, err
	}
	files := lake.filesOf(bookID)
	header, err := os.ReadFile(files.headerPath)
	if err != nil {
		return models.Book{}, fmt.Errorf("read header of book %d: %w", bookID, err)
	}
	body, err := os.ReadFile(files.bodyPath)
	if err != nil {
		return models.Book{}, fmt.Errorf("read body of book %d: %w", bookID, err)
	}
	return models.Book{ID: bookID, Header: string(header), Body: string(body)}, nil
}

func (lake Datalake) filesOf(bookID models.BookID) bookFiles {
	directory := lake.BookDirectory(bookID)
	return bookFiles{
		directory:  directory,
		headerPath: filepath.Join(directory, bookID.String()+headerFileSuffix),
		bodyPath:   filepath.Join(directory, bookID.String()+bodyFileSuffix),
	}
}

func storedBook(bookID models.BookID, files bookFiles) models.StoredBook {
	return models.StoredBook{ID: bookID, Location: filepath.ToSlash(files.directory)}
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
