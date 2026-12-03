package main

import (
	"context"
	"fmt"
	"log/slog"
)

const defaultSplitSets = "base"

type splitConfig struct {
	store   storeConfig
	rawSets string
}

func runSplitTerm(ctx context.Context, arguments []string) error {
	config := splitConfig{}
	flags := newStoreFlags("corpus split-term", &config.store)
	flags.StringVar(&config.rawSets, "set", defaultSplitSets, "comma-separated corpus sets the index holds (smoke, base, update)")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	sets, err := parseSets(config.rawSets)
	if err != nil {
		return err
	}
	_, index, err := buildReferenceIndex(ctx, config.store, sets)
	if err != nil {
		return err
	}
	split, err := index.BalancedSplit()
	if err != nil {
		return err
	}
	slog.Info("[CORPUS] balanced split term", "sets", sets, "term", split.Term,
		"lower_postings", split.Lower, "upper_postings", split.Upper)
	fmt.Println(split.Term)
	return nil
}
