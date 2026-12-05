package memindex

import (
	"context"
	"fmt"
	"sync/atomic"

	"boogle-engine/internal/models"
	"boogle-engine/internal/search"
)

// ErrNothingLoaded means a live index was asked to answer before its first version was loaded.
var ErrNothingLoaded = fmt.Errorf("%w: no index snapshot loaded yet", search.ErrIndexNotLoaded)

var (
	_ search.Index        = (*Live)(nil)
	_ search.CatalogStore = (*Live)(nil)
)

// Live answers the search and catalog ports from the index version loaded last, and swaps to a
// new version at once, without stopping requests. A request pinned with Pin keeps answering from
// the version that was current when it started, even if another one is loaded meanwhile.
type Live struct {
	current atomic.Pointer[servedVersion]
}

type servedVersion struct {
	sequence int
	index    *Index
}

type pinnedKey struct{}

// NewLive returns a live index with nothing loaded.
func NewLive() *Live {
	return &Live{}
}

// Swap makes index, published as sequence, the version every new request answers from.
func (live *Live) Swap(sequence int, index *Index) {
	live.current.Store(&servedVersion{sequence: sequence, index: index})
}

// Serving returns the sequence of the version new requests answer from, and false if nothing is
// loaded yet.
func (live *Live) Serving() (int, bool) {
	served := live.current.Load()
	if served == nil {
		return 0, false
	}
	return served.sequence, true
}

// Pin returns a context that answers from the current version for as long as it lives, and that
// version's sequence; false if nothing is loaded yet.
func (live *Live) Pin(ctx context.Context) (context.Context, int, bool) {
	served := live.current.Load()
	if served == nil {
		return ctx, 0, false
	}
	return context.WithValue(ctx, pinnedKey{}, served), served.sequence, true
}

// Search answers from the version pinned in ctx, or else from the current one.
func (live *Live) Search(ctx context.Context, query search.Query) (search.Page, error) {
	served, err := live.version(ctx)
	if err != nil {
		return search.Page{}, err
	}
	return served.index.Search(ctx, query)
}

// PublishedBook answers from the version pinned in ctx, or else from the current one.
func (live *Live) PublishedBook(ctx context.Context, bookID models.BookID) (models.BookMetadata, bool, error) {
	served, err := live.version(ctx)
	if err != nil {
		return models.BookMetadata{}, false, err
	}
	return served.index.PublishedBook(ctx, bookID)
}

// DistinctFilterValues answers from the version pinned in ctx, or else from the current one.
func (live *Live) DistinctFilterValues(ctx context.Context) (search.StoredFilterValues, error) {
	served, err := live.version(ctx)
	if err != nil {
		return search.StoredFilterValues{}, err
	}
	return served.index.DistinctFilterValues(ctx)
}

func (live *Live) version(ctx context.Context) (*servedVersion, error) {
	if pinned, isPinned := ctx.Value(pinnedKey{}).(*servedVersion); isPinned {
		return pinned, nil
	}
	if served := live.current.Load(); served != nil {
		return served, nil
	}
	return nil, ErrNothingLoaded
}
