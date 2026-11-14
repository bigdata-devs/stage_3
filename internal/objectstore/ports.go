package objectstore

import (
	"boogle-engine/internal/indexing"
	"boogle-engine/internal/ingestion"
)

var (
	_ indexing.BookSource = Store{}
	_ ingestion.BookStore = Store{}
)
