package main

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g search.go -d ./,../../internal/api/searchapi,../../internal/api -o ../../api/search -t search --instanceName search

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "boogle-engine/api/search"
	"boogle-engine/internal/api/searchapi"
	"boogle-engine/internal/health"
	"boogle-engine/internal/indexpublisher"
	"boogle-engine/internal/logctx"
	"boogle-engine/internal/memindex"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/search"
)

const (
	indexVersionHeader     = "X-Index-Version"
	snapshotPollInterval   = 2 * time.Second
	snapshotAttemptTimeout = time.Minute
)

var errSnapshotsNeedObjectStore = errors.New("-search-index snapshots needs the shared object store (-object-store) the snapshots are published to")

type versionPinner interface {
	Pin(ctx context.Context) (context.Context, int, bool)
}

type searchSource struct {
	index       search.Index
	catalog     search.CatalogStore
	checks      []health.Check
	versions    versionPinner
	loops       []backgroundLoop
	description string
}

// @title			Boogle Engine Search API
// @version		1.0.0
// @description	Front-end-facing API of the search role of a Boogle Engine worker: keyword search over
// @description	Project Gutenberg books with optional author, language and publication-year filters.
// @description	Browsers may call every endpoint cross-origin (CORS) from the origins in the worker's
// @description	CORS_ALLOWED_ORIGIN setting: any origin (`*`) by default, or an explicit comma-separated list.
// @description	Cross-origin pages may use GET, HEAD and OPTIONS and send the Content-Type header; credentials
// @description	(cookies, Authorization) are never allowed. Preflight OPTIONS requests are answered with 204,
// @description	or 403 `origin_not_allowed` for an origin outside the list.
// @BasePath		/
// @schemes		http
// @tag.name		search
// @tag.description	Keyword search with metadata filters and pagination
func mountSearch(parts *workerParts, config workerConfig, datamart datamartConnection) error {
	source, err := openSearchSource(config, datamart)
	if err != nil {
		return err
	}
	cors, err := corsPolicyFromEnvironment()
	if err != nil {
		return err
	}
	searchRoutes, err := newSearchRouter(source.index, source.catalog)
	if err != nil {
		return err
	}
	if err := parts.health.Add(string(searchRole), source.checks...); err != nil {
		return err
	}
	parts.loops = append(parts.loops, source.loops...)
	mountPublicSearch(parts.router, source.announceVersion(cors.Wrap(searchRoutes)))
	mountSwagger(parts.router, searchRole)
	slog.Info("[SEARCH] role ready", "index_source", source.description, "cors_allowed_origins", strings.Join(cors.AllowedOrigins(), ","))
	return nil
}

func openSearchSource(config workerConfig, datamart datamartConnection) (searchSource, error) {
	switch {
	case config.snapshot.indexFile != "":
		return snapshotSource(config.snapshot.indexFile)
	case config.snapshot.followsPublished():
		return publishedSnapshotsSource(config, datamart)
	default:
		return datamartSource(datamart)
	}
}

func datamartSource(datamart datamartConnection) (searchSource, error) {
	client, err := datamart.mongo()
	if err != nil {
		return searchSource{}, err
	}
	reader := mongodb.NewDatamartReader(client)
	checks := []health.Check{datamartCheck(client), publishedIndexCheck(client)}
	return searchSource{index: mongodb.NewSearchIndex(reader), catalog: reader, checks: checks, description: "datamart"}, nil
}

func snapshotSource(path string) (searchSource, error) {
	index, err := loadIndexSnapshot(path)
	if err != nil {
		return searchSource{}, err
	}
	checks := []health.Check{indexSnapshotCheck(index, path)}
	return searchSource{index: index, catalog: index, checks: checks, description: "snapshot " + path}, nil
}

func publishedSnapshotsSource(config workerConfig, datamart datamartConnection) (searchSource, error) {
	if config.objectStoreURL == "" {
		return searchSource{}, errSnapshotsNeedObjectStore
	}
	client, err := datamart.mongo()
	if err != nil {
		return searchSource{}, err
	}
	opened, err := openObjectStore(config.objectStoreURL)
	if err != nil {
		return searchSource{}, err
	}
	live := memindex.NewLive()
	ports := indexpublisher.FollowerPorts{Pointer: mongodb.NewSnapshotPointer(client), Snapshots: opened.snapshots, Target: live}
	settings := indexpublisher.FollowerSettings{Interval: snapshotPollInterval, AttemptTimeout: snapshotAttemptTimeout, MaxLag: config.snapshot.maxLag}
	follower, err := indexpublisher.NewFollower(ports, settings)
	if err != nil {
		return searchSource{}, err
	}
	return searchSource{
		index: live, catalog: live, versions: live, loops: []backgroundLoop{follower},
		checks:      []health.Check{{Name: "index_snapshot", Probe: follower.Readiness}},
		description: "published snapshots in " + opened.description,
	}, nil
}

func (source searchSource) announceVersion(next http.Handler) http.Handler {
	if source.versions == nil {
		return next
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx, sequence, pinned := source.versions.Pin(request.Context())
		if pinned {
			writer.Header().Set(indexVersionHeader, strconv.Itoa(sequence))
			ctx = logctx.With(ctx, "index_version", sequence)
		}
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

func mountPublicSearch(router *http.ServeMux, publicAPI http.Handler) {
	for _, prefix := range []string{"/search", "/search/", "/books/"} {
		router.Handle(prefix, publicAPI)
	}
}

func newSearchRouter(index search.Index, store search.CatalogStore) (*http.ServeMux, error) {
	searchHandler, err := buildSearchHandler(index)
	if err != nil {
		return nil, err
	}
	catalogHandler, err := buildCatalogHandler(store)
	if err != nil {
		return nil, err
	}
	router := http.NewServeMux()
	router.HandleFunc("GET /search", searchHandler.Search)
	catalogHandler.RegisterRoutes(router)
	return router, nil
}

func buildSearchHandler(index search.Index) (searchapi.SearchHandler, error) {
	service, err := search.NewService(index)
	if err != nil {
		return searchapi.SearchHandler{}, err
	}
	return searchapi.NewSearchHandler(service)
}

func buildCatalogHandler(store search.CatalogStore) (searchapi.CatalogHandler, error) {
	catalog, err := search.NewCatalogService(store)
	if err != nil {
		return searchapi.CatalogHandler{}, err
	}
	return searchapi.NewCatalogHandler(catalog)
}
