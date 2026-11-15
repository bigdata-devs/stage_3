package logctx

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func newLogger(buffer *bytes.Buffer) *slog.Logger {
	text := slog.NewTextHandler(buffer, &slog.HandlerOptions{ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
		if attr.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return attr
	}})
	return slog.New(NewHandler(text))
}

func TestContextAttributesComeFirstAndKeepTheirOrder(t *testing.T) {
	var buffer bytes.Buffer
	logger := newLogger(&buffer).With("node", "lab-pc-3")
	ctx := With(context.Background(), "task_id", "ingest:84", "book_id", 84)

	logger.InfoContext(ctx, "book stored", "path", "84/body.txt")

	want := `level=INFO msg="book stored" node=lab-pc-3 task_id=ingest:84 book_id=84 path=84/body.txt`
	if got := strings.TrimSpace(buffer.String()); got != want {
		t.Fatalf("log line\n got: %s\nwant: %s", got, want)
	}
}

func TestRecordValueWinsOverTheContextOne(t *testing.T) {
	var buffer bytes.Buffer
	ctx := With(context.Background(), "book_id", 84, "attempt", 1)

	newLogger(&buffer).WarnContext(ctx, "retrying", "attempt", 2)

	if got := buffer.String(); strings.Count(got, "attempt=") != 1 || !strings.Contains(got, "attempt=2") {
		t.Fatalf("log line %q, want one attempt=2", got)
	}
}

func TestWithAddsToAndReplacesEarlierAttributes(t *testing.T) {
	outer := With(context.Background(), "request_id", "abc", "book_id", 1)
	inner := With(outer, slog.Int("book_id", 2), "task_id", "index:2")

	got := []string{}
	for _, attr := range From(inner) {
		got = append(got, attr.String())
	}
	if strings.Join(got, " ") != "request_id=abc book_id=2 task_id=index:2" {
		t.Fatalf("attributes = %v", got)
	}
	if len(From(outer)) != 2 {
		t.Fatalf("the outer context changed: %v", From(outer))
	}
}

func TestLinesWithoutContextAttributesAreUnchanged(t *testing.T) {
	var buffer bytes.Buffer
	newLogger(&buffer).Info("listening", "address", ":7003")
	if got := strings.TrimSpace(buffer.String()); got != `level=INFO msg=listening address=:7003` {
		t.Fatalf("log line %q", got)
	}
}
