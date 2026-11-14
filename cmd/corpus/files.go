package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"boogle-engine/internal/corpus"
	"boogle-engine/internal/models"
)

const userAgent = "boogle-engine/3.0 (ULPGC Big Data course project)"

type selectionRecord struct {
	CreatedUTC       string `json:"created_utc"`
	Seed             uint64 `json:"seed"`
	CatalogURL       string `json:"catalog_url"`
	CatalogSHA256    string `json:"catalog_sha256"`
	CatalogTextBooks int    `json:"catalog_text_books"`
	SourceURL        string `json:"source_url"`
	SmokeBooks       int    `json:"smoke_books"`
	BaseBooks        int    `json:"base_books"`
	UpdateBooks      int    `json:"update_books"`
	TotalBytes       int64  `json:"total_bytes"`
}

func newSelectionRecord(config selectConfig, catalog []byte, textBooks int, manifest corpus.Manifest) selectionRecord {
	return selectionRecord{
		CreatedUTC:       time.Now().UTC().Format(time.RFC3339),
		Seed:             config.plan.Seed,
		CatalogURL:       config.catalogURL,
		CatalogSHA256:    corpus.Checksum(catalog),
		CatalogTextBooks: textBooks,
		SourceURL:        config.download.sourceURL,
		SmokeBooks:       len(manifest.BookIDs(corpus.SetSmoke)),
		BaseBooks:        len(manifest.BookIDs(corpus.SetBase)),
		UpdateBooks:      len(manifest.BookIDs(corpus.SetUpdate)),
		TotalBytes:       totalBytes(manifest),
	}
}

func writeSelectionRecord(path string, record selectionRecord) error {
	content, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(content, '\n'))
}

func writeManifest(path string, manifest corpus.Manifest) error {
	var buffer bytes.Buffer
	if err := corpus.WriteManifest(&buffer, manifest); err != nil {
		return err
	}
	slog.Info("[CORPUS] manifest written", "path", path, "books", len(manifest), "bytes", totalBytes(manifest))
	return writeFile(path, buffer.Bytes())
}

func writeFile(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func loadCatalog(ctx context.Context, path string, url string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err == nil {
		slog.Info("[CORPUS] using cached catalog", "path", path)
		return content, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	content, err = downloadCatalog(ctx, url)
	if err != nil {
		return nil, err
	}
	slog.Info("[CORPUS] catalog downloaded", "url", url, "bytes", len(content))
	return content, writeFile(path, content)
}

func downloadCatalog(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := (&http.Client{Timeout: 5 * time.Minute}).Do(request)
	if err != nil {
		return nil, fmt.Errorf("download catalog: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download catalog: HTTP %d", response.StatusCode)
	}
	return io.ReadAll(response.Body)
}

func parseBookIDList(raw string) ([]models.BookID, error) {
	bookIDs := []models.BookID{}
	for _, field := range strings.Split(raw, ",") {
		bookID, err := models.ParseBookID(field)
		if err != nil {
			return nil, err
		}
		bookIDs = append(bookIDs, bookID)
	}
	return bookIDs, nil
}
