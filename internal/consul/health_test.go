package consul

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"boogle-engine/internal/discovery"
)

func (fake *fakeAgent) health(writer http.ResponseWriter, request *http.Request) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if request.URL.Query().Get("passing") != "1" {
		http.Error(writer, "the probe must ask for passing instances only", http.StatusBadRequest)
		return
	}
	entries := []healthEntry{}
	for _, service := range fake.services {
		if service.Name != request.PathValue("name") {
			continue
		}
		entry := healthEntry{}
		entry.Node.Node = "consul-" + service.Meta["node"]
		entry.Service.ID, entry.Service.Address, entry.Service.Port = service.ID, service.Address, service.Port
		entry.Service.Meta = service.Meta
		entries = append(entries, entry)
	}
	_ = json.NewEncoder(writer).Encode(entries)
}

func TestPassingInstancesListsTheAdvertisedAddressAndNodeOfTheService(t *testing.T) {
	_, agent := newFakeAgent(t)
	ctx := context.Background()
	searchOnNodeB := discovery.Instance{Role: "search", Node: "node-b", Host: "192.168.1.21", Port: 7003,
		ReadyPath: "/health/ready/search", Roles: "search"}
	indexOnNodeA := discovery.Instance{Role: "indexing", Node: "node-a", Host: "192.168.1.20", Port: 7002,
		ReadyPath: "/health/ready/indexing", Roles: "indexing"}
	for _, instance := range []discovery.Instance{searchOnNodeB, indexOnNodeA, searchOnNodeA} {
		if err := agent.Register(ctx, instance); err != nil {
			t.Fatalf("Register: %v", err)
		}
	}

	instances, err := agent.PassingInstances(ctx, "boogle-search")

	if err != nil {
		t.Fatalf("PassingInstances: %v", err)
	}
	want := []PassingInstance{
		{ID: "boogle-search-node-a", Node: "node-a", Address: "192.168.1.20", Port: 7003},
		{ID: "boogle-search-node-b", Node: "node-b", Address: "192.168.1.21", Port: 7003},
	}
	if !reflect.DeepEqual(instances, want) {
		t.Fatalf("instances = %+v, want %+v", instances, want)
	}
}
