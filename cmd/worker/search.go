package main

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g search.go -d ./,../../internal/api/searchapi,../../internal/api -o ../../api/search -t search --instanceName search

import (
	"log/slog"
	"net/http"
	"strings"

	_ "boogle-engine/api/search"
	"boogle-engine/internal/api/searchapi"
	"boogle-engine/internal/mongodb"
	"boogle-engine/internal/search"
)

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
func mountSearch(parts *workerParts, _ workerConfig, datamart datamartConnection) error {
	client, err := datamart.mongo()
	if err != nil {
		return err
	}
	cors, err := corsPolicyFromEnvironment()
	if err != nil {
		return err
	}
	reader := mongodb.NewDatamartReader(client)
	searchRoutes, err := newSearchRouter(mongodb.NewSearchIndex(reader), reader)
	if err != nil {
		return err
	}
	if err := parts.health.Add(string(searchRole), datamartCheck(client), publishedIndexCheck(client)); err != nil {
		return err
	}
	mountPublicSearch(parts.router, cors.Wrap(searchRoutes))
	mountSwagger(parts.router, searchRole)
	slog.Info("[SEARCH] role ready", "cors_allowed_origins", strings.Join(cors.AllowedOrigins(), ","))
	return nil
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
