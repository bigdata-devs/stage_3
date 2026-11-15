package discovery

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type memoryRegistry struct {
	mutex      sync.Mutex
	services   map[string]Instance
	registered int
	failures   int
}

func newMemoryRegistry() *memoryRegistry {
	return &memoryRegistry{services: map[string]Instance{}}
}

func (registry *memoryRegistry) Register(_ context.Context, instance Instance) error {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	if registry.failures > 0 {
		registry.failures--
		return errors.New("agent not started yet")
	}
	registry.services[instance.ID()] = instance
	registry.registered++
	return nil
}

func (registry *memoryRegistry) Registered(_ context.Context, id string) (bool, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	_, found := registry.services[id]
	return found, nil
}

func (registry *memoryRegistry) Deregister(_ context.Context, id string) error {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	delete(registry.services, id)
	return nil
}

func (registry *memoryRegistry) count() (int, int) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	return len(registry.services), registry.registered
}

var workerInstances = []Instance{
	{Role: "search", Node: "node-a", Host: "10.0.0.5", Port: 7000, ReadyPath: "/health/ready/search"},
	{Role: "ingestion", Node: "node-a", Host: "10.0.0.5", Port: 7000, ReadyPath: "/health/ready/ingestion"},
}

func TestInstanceIDIsPerRoleAndNode(t *testing.T) {
	if got := workerInstances[0].ID(); got != "boogle-search-node-a" {
		t.Fatalf("ID = %q, want boogle-search-node-a", got)
	}
}

func TestAnnouncerRetriesUntilTheRegistryAcceptsAndRestoresLostEntries(t *testing.T) {
	registry := newMemoryRegistry()
	registry.failures = 1
	announcer, err := NewAnnouncer(registry, workerInstances, 5*time.Millisecond)
	if err != nil {
		t.Fatalf("NewAnnouncer: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { announcer.Run(ctx); close(done) }()

	waitFor(t, func() bool { active, _ := registry.count(); return active == 2 })
	if err := registry.Deregister(ctx, workerInstances[0].ID()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { active, total := registry.count(); return active == 2 && total == 3 })
	cancel()
	<-done

	if err := announcer.Leave(context.Background()); err != nil {
		t.Fatalf("Leave: %v", err)
	}
	if active, _ := registry.count(); active != 0 {
		t.Fatalf("%d instances left after Leave, want 0", active)
	}
}

func TestNewAnnouncerNeedsInstances(t *testing.T) {
	if _, err := NewAnnouncer(newMemoryRegistry(), []Instance{}, time.Second); !errors.Is(err, ErrNoInstance) {
		t.Fatalf("NewAnnouncer without instances = %v, want ErrNoInstance", err)
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not reached within 2s")
		}
		time.Sleep(2 * time.Millisecond)
	}
}
