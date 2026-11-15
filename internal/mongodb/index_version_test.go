package mongodb

import (
	"context"
	"testing"
)

func TestCheckPublishedIndexFollowsThePublishedVersion(t *testing.T) {
	client := liveClient(t)
	resetDatamart(t, client)
	ctx := context.Background()

	if version, err := client.CheckPublishedIndex(ctx); err != nil || version != FirstIndexVersion {
		t.Fatalf("empty datamart: CheckPublishedIndex = %d, %v; want version %d and no error", version, err, FirstIndexVersion)
	}
	if _, err := NewBookIndexer(client).Rebuild(ctx, booksOf(sampleInput(1, "whale"))); err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if version, err := client.CheckPublishedIndex(ctx); err != nil || version != FirstIndexVersion+1 {
		t.Fatalf("after a rebuild: CheckPublishedIndex = %d, %v; want version %d", version, err, FirstIndexVersion+1)
	}
}

func TestCheckPublishedIndexFailsWithoutTheDatamart(t *testing.T) {
	client := liveClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.CheckPublishedIndex(ctx); err == nil {
		t.Fatal("CheckPublishedIndex with a cancelled context succeeded, want an error")
	}
}
