package corpus

import (
	"context"
	"errors"

	"boogle-engine/internal/models"
)

// Problem describes a manifest book that the mirror does not hold byte for byte.
type Problem struct {
	Entry  Entry
	Reason string
}

// Problem reasons.
const (
	ReasonMissing     = "missing from the mirror"
	ReasonCorrupted   = "mirror file differs from the manifest"
	ReasonUnavailable = "the source no longer serves this book"
	ReasonChanged     = "the source now serves different bytes"
)

// Verify checks every manifest entry against the mirror without downloading anything.
func Verify(mirror Mirror, manifest Manifest) ([]Problem, error) {
	problems := []Problem{}
	for _, entry := range manifest {
		content, found, err := mirror.Read(entry.BookID)
		if err != nil {
			return nil, err
		}
		if !found {
			problems = append(problems, Problem{Entry: entry, Reason: ReasonMissing})
		} else if !entry.Matches(content) {
			problems = append(problems, Problem{Entry: entry, Reason: ReasonCorrupted})
		}
	}
	return problems, nil
}

// Restore downloads every manifest book the mirror lacks or holds with different bytes, and
// writes it only when the download matches the manifest checksum. Books the source no longer
// serves, or now serves with different bytes, are returned as problems: the mirror archive kept
// by the team is then the only exact copy of them.
func (collector *Collector) Restore(ctx context.Context, manifest Manifest) ([]Problem, error) {
	problems := []Problem{}
	for _, entry := range manifest {
		reason, err := collector.restoreEntry(ctx, entry)
		if err != nil {
			return nil, err
		}
		if reason != "" {
			collector.logger.Warn("[CORPUS] book not restored", "book_id", entry.BookID, "reason", reason)
			problems = append(problems, Problem{Entry: entry, Reason: reason})
		}
	}
	return problems, nil
}

func (collector *Collector) restoreEntry(ctx context.Context, entry Entry) (string, error) {
	content, found, err := collector.mirror.Read(entry.BookID)
	if err != nil || (found && entry.Matches(content)) {
		return "", err
	}
	content, err = collector.download(ctx, entry.BookID)
	if errors.Is(err, models.ErrBookUnavailable) {
		return ReasonUnavailable, nil
	}
	if err != nil {
		return "", err
	}
	if !entry.Matches(content) {
		return ReasonChanged, nil
	}
	collector.logger.Info("[CORPUS] book restored", "book_id", entry.BookID, "bytes", entry.Bytes)
	return "", collector.mirror.Write(entry.BookID, content)
}
