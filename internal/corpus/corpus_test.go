package corpus

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"boogle-engine/internal/models"
)

type fakeSource struct {
	texts    map[models.BookID]string
	failures map[models.BookID][]error
	calls    []models.BookID
}

func newFakeSource() *fakeSource {
	return &fakeSource{texts: map[models.BookID]string{}, failures: map[models.BookID][]error{}}
}

func (source *fakeSource) FetchText(_ context.Context, bookID models.BookID) (string, error) {
	source.calls = append(source.calls, bookID)
	if pending := source.failures[bookID]; len(pending) > 0 {
		source.failures[bookID] = pending[1:]
		return "", pending[0]
	}
	text, found := source.texts[bookID]
	if !found {
		return "", fmt.Errorf("%w: book %d (HTTP 404)", models.ErrBookUnavailable, bookID)
	}
	return text, nil
}

type memoryMirror map[models.BookID][]byte

func (mirror memoryMirror) Read(bookID models.BookID) ([]byte, bool, error) {
	content, found := mirror[bookID]
	return content, found, nil
}

func (mirror memoryMirror) Write(bookID models.BookID, content []byte) error {
	mirror[bookID] = content
	return nil
}

func bookText(bookID models.BookID) string {
	return fmt.Sprintf("Title: Book %d\n*** START OF THE PROJECT GUTENBERG EBOOK %d ***\nbody of %d\n*** END OF THE PROJECT GUTENBERG EBOOK %d ***\n",
		bookID, bookID, bookID, bookID)
}

func newTestCollector(t *testing.T, source TextSource, mirror Mirror) (*Collector, *[]time.Duration) {
	t.Helper()
	collector, err := NewCollector(source, mirror, Pacing{Delay: 2 * time.Second, Attempts: 3, InitialBackoff: time.Second},
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sleeps := &[]time.Duration{}
	collector.sleep = func(_ context.Context, duration time.Duration) error {
		*sleeps = append(*sleeps, duration)
		return nil
	}
	return collector, sleeps
}

func TestManifestRoundTrip(t *testing.T) {
	manifest := Manifest{NewEntry(SetSmoke, 1342, []byte("pride")), NewEntry(SetBase, 7, []byte("seven")), NewEntry(SetUpdate, 9, []byte("nine"))}
	var buffer bytes.Buffer
	if err := WriteManifest(&buffer, manifest); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(buffer.String(), "set,book_id,bytes,sha256\nsmoke,1342,5,") {
		t.Fatalf("unexpected manifest text %q", buffer.String())
	}
	parsed, err := ReadManifest(&buffer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(parsed, manifest) {
		t.Fatalf("expected %+v, got %+v", manifest, parsed)
	}
}

func TestReadManifestRejectsInvalidRows(t *testing.T) {
	validHash := Checksum([]byte("x"))
	cases := map[string]string{
		"missing header": "base,1,1," + validHash + "\n",
		"unknown set":    "set,book_id,bytes,sha256\nextra,1,1," + validHash + "\n",
		"bad book id":    "set,book_id,bytes,sha256\nbase,abc,1," + validHash + "\n",
		"bad size":       "set,book_id,bytes,sha256\nbase,1,0," + validHash + "\n",
		"bad hash":       "set,book_id,bytes,sha256\nbase,1,1," + strings.ToUpper(validHash) + "\n",
		"duplicate book": "set,book_id,bytes,sha256\nbase,1,1," + validHash + "\nupdate,1,1," + validHash + "\n",
	}
	for name, text := range cases {
		if _, err := ReadManifest(strings.NewReader(text)); !errors.Is(err, ErrInvalidManifest) {
			t.Errorf("%s: expected ErrInvalidManifest, got %v", name, err)
		}
	}
}

func TestReadTextBookIDsKeepsOnlyTextRowsInOrder(t *testing.T) {
	catalog := "Text#,Type,Issued,Title,Language\n" +
		"20,Text,2000-01-01,\"Two\nLines, and a comma\",en\n" +
		"5,Sound,2000-01-01,Audio,en\n" +
		"3,Text,2000-01-01,Three,fr\n"
	bookIDs, err := ReadTextBookIDs(strings.NewReader(catalog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Equal(bookIDs, []models.BookID{3, 20}) {
		t.Fatalf("expected [3 20], got %v", bookIDs)
	}
}

func TestReadTextBookIDsRejectsCatalogWithoutColumns(t *testing.T) {
	if _, err := ReadTextBookIDs(strings.NewReader("Id,Kind\n1,Text\n")); !errors.Is(err, ErrInvalidCatalog) {
		t.Fatalf("expected ErrInvalidCatalog, got %v", err)
	}
}

func TestRankCandidatesIsReproducibleFromTheSeed(t *testing.T) {
	candidates := []models.BookID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 3}
	ranked := RankCandidates(candidates, []models.BookID{4}, 2026)
	if !slices.Equal(ranked, RankCandidates(slices.Clone(candidates), []models.BookID{4}, 2026)) {
		t.Fatal("same seed gave a different order")
	}
	if len(ranked) != 9 || slices.Contains(ranked, 4) {
		t.Fatalf("expected 9 unique candidates without 4, got %v", ranked)
	}
	for index := 1; index < len(ranked); index++ {
		if rankKey(2026, ranked[index-1]) > rankKey(2026, ranked[index]) {
			t.Fatalf("order does not follow the SHA-256 keys: %v", ranked)
		}
	}
	if slices.Equal(ranked, RankCandidates(candidates, []models.BookID{4}, 2027)) {
		t.Fatal("a different seed gave the same order")
	}
}

func TestSelectFillsSmokeThenBaseThenUpdateSkippingUnusableBooks(t *testing.T) {
	source := newFakeSource()
	candidates := []models.BookID{}
	for bookID := models.BookID(1); bookID <= 30; bookID++ {
		source.texts[bookID] = bookText(bookID)
		candidates = append(candidates, bookID)
	}
	ranked := RankCandidates(candidates, []models.BookID{1}, 7)
	delete(source.texts, ranked[0])
	source.texts[ranked[1]] = "no markers here"
	collector, _ := newTestCollector(t, source, memoryMirror{})
	manifest, err := collector.Select(context.Background(), Plan{Seed: 7, SmokeBookIDs: []models.BookID{1}, BaseSize: 3, UpdateSize: 2}, candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertIDs(t, manifest.BookIDs(SetSmoke), []models.BookID{1})
	assertIDs(t, manifest.BookIDs(SetBase), ranked[2:5])
	assertIDs(t, manifest.BookIDs(SetUpdate), ranked[5:7])
}

func TestSelectRerunReadsTheMirrorInsteadOfDownloading(t *testing.T) {
	source := newFakeSource()
	for bookID := models.BookID(1); bookID <= 5; bookID++ {
		source.texts[bookID] = bookText(bookID)
	}
	mirror := memoryMirror{}
	plan := Plan{Seed: 1, SmokeBookIDs: []models.BookID{1}, BaseSize: 2, UpdateSize: 1}
	collector, _ := newTestCollector(t, source, mirror)
	first, err := collector.Select(context.Background(), plan, []models.BookID{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	downloads := len(source.calls)
	second, err := collector.Select(context.Background(), plan, []models.BookID{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(source.calls) != downloads || !slices.Equal(first, second) {
		t.Fatalf("rerun downloaded %d more books or changed the manifest", len(source.calls)-downloads)
	}
}

func TestSelectFailsWhenASmokeBookIsUnusable(t *testing.T) {
	collector, _ := newTestCollector(t, newFakeSource(), memoryMirror{})
	if _, err := collector.Select(context.Background(), Plan{SmokeBookIDs: []models.BookID{1}}, nil); err == nil {
		t.Fatal("expected an error")
	}
}

func TestSelectFailsWhenCandidatesRunOut(t *testing.T) {
	source := newFakeSource()
	source.texts[2] = bookText(2)
	collector, _ := newTestCollector(t, source, memoryMirror{})
	_, err := collector.Select(context.Background(), Plan{BaseSize: 2}, []models.BookID{2, 3})
	if !errors.Is(err, ErrNotEnoughBooks) {
		t.Fatalf("expected ErrNotEnoughBooks, got %v", err)
	}
}

func TestDownloadsArePacedAndTransientFailuresRetriedWithBackoff(t *testing.T) {
	source := newFakeSource()
	source.texts[1], source.texts[2] = bookText(1), bookText(2)
	transient := fmt.Errorf("%w: HTTP 503", models.ErrTransient)
	source.failures[2] = []error{transient, transient}
	collector, sleeps := newTestCollector(t, source, memoryMirror{})
	if _, err := collector.Select(context.Background(), Plan{SmokeBookIDs: []models.BookID{1, 2}}, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []time.Duration{2 * time.Second, time.Second, 2 * time.Second, 2 * time.Second, 2 * time.Second}
	if !slices.Equal(*sleeps, expected) {
		t.Fatalf("expected sleeps %v, got %v", expected, *sleeps)
	}
}

func TestDownloadGivesUpAfterTheLastAttempt(t *testing.T) {
	source := newFakeSource()
	source.texts[1] = bookText(1)
	transient := fmt.Errorf("%w: HTTP 503", models.ErrTransient)
	source.failures[1] = []error{transient, transient, transient}
	collector, _ := newTestCollector(t, source, memoryMirror{})
	_, err := collector.Select(context.Background(), Plan{SmokeBookIDs: []models.BookID{1}}, nil)
	if !errors.Is(err, models.ErrTransient) || len(source.calls) != 3 {
		t.Fatalf("expected ErrTransient after 3 calls, got %v after %d", err, len(source.calls))
	}
}

func TestVerifyReportsMissingAndCorruptedBooks(t *testing.T) {
	manifest := Manifest{NewEntry(SetBase, 1, []byte("one")), NewEntry(SetBase, 2, []byte("two")), NewEntry(SetBase, 3, []byte("three"))}
	mirror := memoryMirror{1: []byte("one"), 3: []byte("THREE")}
	problems, err := Verify(mirror, manifest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []Problem{{Entry: manifest[1], Reason: ReasonMissing}, {Entry: manifest[2], Reason: ReasonCorrupted}}
	if !slices.Equal(problems, expected) {
		t.Fatalf("expected %+v, got %+v", expected, problems)
	}
}

func TestRestoreWritesOnlyBooksThatMatchTheManifest(t *testing.T) {
	source := newFakeSource()
	source.texts[1], source.texts[2] = bookText(1), "regenerated "+bookText(2)
	manifest := Manifest{
		NewEntry(SetBase, 1, []byte(bookText(1))),
		NewEntry(SetBase, 2, []byte(bookText(2))),
		NewEntry(SetBase, 3, []byte(bookText(3))),
		NewEntry(SetBase, 4, []byte(bookText(4))),
	}
	mirror := memoryMirror{4: []byte(bookText(4))}
	collector, _ := newTestCollector(t, source, mirror)
	problems, err := collector.Restore(context.Background(), manifest)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []Problem{{Entry: manifest[1], Reason: ReasonChanged}, {Entry: manifest[2], Reason: ReasonUnavailable}}
	if !slices.Equal(problems, expected) {
		t.Fatalf("expected %+v, got %+v", expected, problems)
	}
	if _, found := mirror[2]; found || !manifest[0].Matches(mirror[1]) {
		t.Fatalf("mirror holds %v", mirror)
	}
	assertIDs(t, source.calls, []models.BookID{1, 2, 3})
}

func assertIDs(t *testing.T, actual []models.BookID, expected []models.BookID) {
	t.Helper()
	if !slices.Equal(actual, expected) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}
