package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"boogle-engine/internal/mongodb"
)

var errNoDatamart = errors.New("this worker has no indexing or search role, so it opened no datamart")

type datamartConnection struct {
	client mongodb.Client
	opened bool
}

func openDatamartFor(roles roleSet) (datamartConnection, error) {
	if !roles.needsDatamart() {
		return datamartConnection{}, nil
	}
	client, err := connectDatamart()
	if err != nil {
		return datamartConnection{}, err
	}
	slog.Info("[WORKER] datamart connected", "datamart", client.Describe())
	return datamartConnection{client: client, opened: true}, nil
}

func (connection datamartConnection) mongo() (mongodb.Client, error) {
	if !connection.opened {
		return mongodb.Client{}, errNoDatamart
	}
	return connection.client, nil
}

func (connection datamartConnection) close() {
	if !connection.opened {
		return
	}
	if err := connection.client.Close(context.Background()); err != nil {
		slog.Error("[WORKER] close datamart", "error", err)
	}
}

func connectDatamart() (mongodb.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mongodb.DefaultConnectTimeout)
	defer cancel()
	client, err := mongodb.Connect(ctx, mongodb.ConfigFromEnvironment(), mongodb.DefaultConnectTimeout)
	if err != nil {
		return mongodb.Client{}, fmt.Errorf("connect to datamart: %w", err)
	}
	if err := client.EnsureIndexes(ctx); err != nil {
		if closeErr := client.Close(context.Background()); closeErr != nil {
			slog.Error("[WORKER] close datamart after failed index setup", "error", closeErr)
		}
		return mongodb.Client{}, fmt.Errorf("ensure datamart indexes: %w", err)
	}
	return client, nil
}
