package mongodb

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

const liveTestDatabase = "boogle_mongodb_test"

var (
	liveMongoConfig    Config
	liveMongoAvailable bool
)

func TestMain(m *testing.M) {
	liveMongoConfig = ConfigFromEnvironment()
	liveMongoConfig.Database = liveTestDatabase
	liveMongoAvailable = Available(context.Background(), liveMongoConfig)
	if !liveMongoAvailable {
		fmt.Fprintf(os.Stderr, "no MongoDB reachable at %s; the live tests of this package will skip (set MONGO_URI or start a server)\n", RedactURI(liveMongoConfig.URI))
	}
	os.Exit(m.Run())
}

func liveConfig(t testing.TB) Config {
	t.Helper()
	if !liveMongoAvailable {
		t.Skipf("no MongoDB reachable at %s; set MONGO_URI or start a server", RedactURI(liveMongoConfig.URI))
	}
	return liveMongoConfig
}

func TestConnectAndCloseRoundTrip(t *testing.T) {
	config := liveConfig(t)
	client, err := Connect(context.Background(), config, DefaultConnectTimeout)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() {
		if err := client.Close(context.Background()); err != nil {
			t.Fatalf("unexpected close error: %v", err)
		}
	}()

	if err := client.Ping(context.Background(), DefaultConnectTimeout); err != nil {
		t.Fatalf("unexpected ping error: %v", err)
	}
	if name := client.Database().Name(); name != config.Database {
		t.Fatalf("expected database %q, got %q", config.Database, name)
	}
}

func TestEnsureIndexesIsIdempotent(t *testing.T) {
	config := liveConfig(t)
	client, err := Connect(context.Background(), config, DefaultConnectTimeout)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() {
		if err := client.Close(context.Background()); err != nil {
			t.Fatalf("unexpected close error: %v", err)
		}
	}()
	resetDatamart(t, client)

	for run := 1; run <= 2; run++ {
		if err := client.EnsureIndexes(context.Background()); err != nil {
			t.Fatalf("run %d: unexpected error: %v", run, err)
		}
	}

	assertPointer(t, client, versionPointer{Current: FirstIndexVersion})
	assertBookIndexesPresent(t, client)
	assertPostingIndexesPresent(t, client)
}

func countIndexes(t *testing.T, collection *mongo.Collection) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	names, err := collection.Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes of %s: %v", collection.Name(), err)
	}
	count := 0
	for names.Next(ctx) {
		var document struct {
			Name string `bson:"name"`
		}
		if err := names.Decode(&document); err != nil {
			t.Fatalf("decode index of %s: %v", collection.Name(), err)
		}
		if document.Name != "_id_" {
			count++
		}
	}
	if err := names.Err(); err != nil {
		t.Fatalf("iterate indexes of %s: %v", collection.Name(), err)
	}
	return count
}

func TestClientsWriteAndReadWithAMajority(t *testing.T) {
	applied := clientOptions("mongodb://a:27017,b:27017,c:27017/?replicaSet=boogle")
	if err := applied.Validate(); err != nil {
		t.Fatalf("client options: %v", err)
	}
	if applied.WriteConcern == nil || applied.WriteConcern.W != "majority" {
		t.Errorf("write concern = %+v, want majority", applied.WriteConcern)
	}
	if applied.ReadConcern == nil || applied.ReadConcern.Level != "majority" {
		t.Errorf("read concern = %+v, want majority", applied.ReadConcern)
	}
	if applied.ReplicaSet == nil || *applied.ReplicaSet != "boogle" || len(applied.Hosts) != 3 {
		t.Errorf("replica set %v with hosts %v, want boogle with the three members", applied.ReplicaSet, applied.Hosts)
	}
}
