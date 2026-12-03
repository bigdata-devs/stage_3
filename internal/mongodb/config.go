package mongodb

import (
	"os"
)

const (
	DefaultURI      = "mongodb://localhost:27017"
	DefaultDatabase = "boogle"

	uriEnvironmentVariable               = "MONGO_URI"
	databaseEnvironmentVariable          = "MONGO_DATABASE"
	postingsSplitTermEnvironmentVariable = "MONGO_POSTINGS_SPLIT_TERM"
)

// Config says which MongoDB database to use. PostingsSplitTerm, set only in Design B
// (DECISIONS.md #3), makes every new postings collection sharded by term: the terms before it go to
// the shards of the lower postings zone, the rest to the upper one. Empty, nothing is sharded.
type Config struct {
	URI               string
	Database          string
	PostingsSplitTerm string
}

func ConfigFromEnvironment() Config {
	return Config{
		URI:               readEnvironmentOr(uriEnvironmentVariable, DefaultURI),
		Database:          readEnvironmentOr(databaseEnvironmentVariable, DefaultDatabase),
		PostingsSplitTerm: os.Getenv(postingsSplitTermEnvironmentVariable),
	}
}

func readEnvironmentOr(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
