package httpclient

import "boogle-engine/internal/control"

var (
	_ control.SearchService      = SearchClient{}
	_ control.DatalakeBookLister = IngestionClient{}
)
