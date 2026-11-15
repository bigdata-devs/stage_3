// Package logctx carries log attributes in a context.Context, so the IDs of the work in progress
// (task, book, request) reach every log line written while doing it, in any package and through
// any port, without passing a logger around. The process installs Handler once; code that logs
// with the slog *Context functions then gets the attributes its caller attached.
package logctx

import (
	"context"
	"log/slog"
	"slices"
	"time"
)

type contextKey struct{}

// With returns a context whose log lines also carry args, given as slog key-value pairs or
// slog.Attr values. Attributes already attached stay; a repeated key keeps its newest value.
func With(ctx context.Context, args ...any) context.Context {
	added := attrsOf(args)
	merged := make([]slog.Attr, 0, len(added)+len(From(ctx)))
	for _, attr := range From(ctx) {
		if !hasKey(added, attr.Key) {
			merged = append(merged, attr)
		}
	}
	return context.WithValue(ctx, contextKey{}, append(merged, added...))
}

// From returns the attributes attached to ctx, oldest first.
func From(ctx context.Context) []slog.Attr {
	attrs, _ := ctx.Value(contextKey{}).([]slog.Attr)
	return attrs
}

func attrsOf(args []any) []slog.Attr {
	record := slog.NewRecord(time.Time{}, slog.LevelInfo, "", 0)
	record.Add(args...)
	attrs := make([]slog.Attr, 0, record.NumAttrs())
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, attr)
		return true
	})
	return attrs
}

func hasKey(attrs []slog.Attr, key string) bool {
	return slices.ContainsFunc(attrs, func(attr slog.Attr) bool { return attr.Key == key })
}

// Handler adds the attributes of each record's context before the record's own attributes. A
// record that already has an attribute with the same key keeps its own value.
type Handler struct {
	next slog.Handler
}

// NewHandler wraps next.
func NewHandler(next slog.Handler) Handler {
	return Handler{next: next}
}

// Enabled reports whether next handles the level.
func (handler Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return handler.next.Enabled(ctx, level)
}

// Handle writes the record through next with the context's attributes first.
func (handler Handler) Handle(ctx context.Context, record slog.Record) error {
	attached := From(ctx)
	if len(attached) == 0 {
		return handler.next.Handle(ctx, record)
	}
	own := make([]slog.Attr, 0, record.NumAttrs())
	record.Attrs(func(attr slog.Attr) bool {
		own = append(own, attr)
		return true
	})
	enriched := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	for _, attr := range attached {
		if !hasKey(own, attr.Key) {
			enriched.AddAttrs(attr)
		}
	}
	enriched.AddAttrs(own...)
	return handler.next.Handle(ctx, enriched)
}

// WithAttrs returns a handler whose next handler carries attrs.
func (handler Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return Handler{next: handler.next.WithAttrs(attrs)}
}

// WithGroup returns a handler whose next handler opens the group.
func (handler Handler) WithGroup(name string) slog.Handler {
	return Handler{next: handler.next.WithGroup(name)}
}
