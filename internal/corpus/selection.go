package corpus

import (
	"context"
	"errors"
	"fmt"

	"boogle-engine/internal/models"
)

// ErrNotEnoughBooks means the ranked candidates ran out before the base and update sets were full.
var ErrNotEnoughBooks = errors.New("not enough usable candidate books")

// Plan describes the corpus to select: the fixed smoke books, the seed that ranks the candidates
// and how many usable books the base and update sets take, in that order.
type Plan struct {
	Seed         uint64
	SmokeBookIDs []models.BookID
	BaseSize     int
	UpdateSize   int
}

// Select builds the manifest: every smoke book must be usable; then the candidates, ranked with
// RankCandidates, fill the base set and then the update set, skipping books that cannot be
// downloaded or split. Every selected book ends up in the mirror, so a rerun downloads nothing new.
func (collector *Collector) Select(ctx context.Context, plan Plan, candidates []models.BookID) (Manifest, error) {
	manifest, err := collector.selectSmoke(ctx, plan.SmokeBookIDs)
	if err != nil {
		return nil, err
	}
	ranked := RankCandidates(candidates, plan.SmokeBookIDs, plan.Seed)
	sizes := map[Set]int{SetBase: plan.BaseSize, SetUpdate: plan.UpdateSize}
	for _, bookID := range ranked {
		set, isOpen := nextOpenSet(manifest, sizes)
		if !isOpen {
			return manifest, nil
		}
		content, available, err := collector.acquire(ctx, bookID)
		if err != nil {
			return nil, err
		}
		if available {
			manifest = collector.appendEntry(manifest, NewEntry(set, bookID, content))
		}
	}
	if _, isOpen := nextOpenSet(manifest, sizes); isOpen {
		return nil, fmt.Errorf("%w: %d ranked candidates", ErrNotEnoughBooks, len(ranked))
	}
	return manifest, nil
}

func (collector *Collector) selectSmoke(ctx context.Context, smokeBookIDs []models.BookID) (Manifest, error) {
	manifest := Manifest{}
	for _, bookID := range smokeBookIDs {
		content, available, err := collector.acquire(ctx, bookID)
		if err != nil {
			return nil, err
		}
		if !available {
			return nil, fmt.Errorf("smoke book %d is not usable", bookID)
		}
		manifest = collector.appendEntry(manifest, NewEntry(SetSmoke, bookID, content))
	}
	return manifest, nil
}

func (collector *Collector) appendEntry(manifest Manifest, entry Entry) Manifest {
	collector.logger.Info("[CORPUS] book selected", "set", entry.Set, "book_id", entry.BookID, "bytes", entry.Bytes,
		"selected", len(manifest)+1)
	return append(manifest, entry)
}

func nextOpenSet(manifest Manifest, sizes map[Set]int) (Set, bool) {
	for _, set := range []Set{SetBase, SetUpdate} {
		if len(manifest.BookIDs(set)) < sizes[set] {
			return set, true
		}
	}
	return "", false
}
