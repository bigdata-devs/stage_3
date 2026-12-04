package consul

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"boogle-engine/internal/discovery"
)

type fakeAgent struct {
	mutex    sync.Mutex
	services map[string]registration
	tokens   []string
}

func newFakeAgent(t *testing.T) (*fakeAgent, Agent) {
	t.Helper()
	fake := &fakeAgent{services: map[string]registration{}}
	router := http.NewServeMux()
	router.HandleFunc("PUT /v1/agent/service/register", fake.register)
	router.HandleFunc("GET /v1/agent/service/{id}", fake.get)
	router.HandleFunc("PUT /v1/agent/service/deregister/{id}", fake.deregister)
	router.HandleFunc("GET /v1/health/service/{name}", fake.health)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	agent, err := NewAgent(server.URL, "secret-token")
	if err != nil {
		t.Fatalf("NewAgent: %v", err)
	}
	return fake, agent
}

func (fake *fakeAgent) register(writer http.ResponseWriter, request *http.Request) {
	var body registration
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.tokens = append(fake.tokens, request.Header.Get("X-Consul-Token"))
	fake.services[body.ID] = body
}

func (fake *fakeAgent) get(writer http.ResponseWriter, request *http.Request) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if _, found := fake.services[request.PathValue("id")]; !found {
		http.Error(writer, "unknown service ID", http.StatusNotFound)
	}
}

func (fake *fakeAgent) deregister(writer http.ResponseWriter, request *http.Request) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if _, found := fake.services[request.PathValue("id")]; !found {
		http.Error(writer, "unknown service ID", http.StatusNotFound)
		return
	}
	delete(fake.services, request.PathValue("id"))
}

var searchOnNodeA = discovery.Instance{Role: "search", Node: "node-a", Host: "192.168.1.20", Port: 7003, ReadyPath: "/health/ready/search", Roles: "search"}

func TestRegisterSendsTheAdvertisedAddressAndTheReadinessCheck(t *testing.T) {
	fake, agent := newFakeAgent(t)
	if err := agent.Register(context.Background(), searchOnNodeA); err != nil {
		t.Fatalf("Register: %v", err)
	}
	got := fake.services["boogle-search-node-a"]
	if got.Name != "boogle-search" || got.Address != "192.168.1.20" || got.Port != 7003 {
		t.Fatalf("registration = %+v, want boogle-search at 192.168.1.20:7003", got)
	}
	if got.Check.HTTP != "http://192.168.1.20:7003/health/ready/search" || got.Check.Interval != "2s" || got.Check.DeregisterCriticalServiceAfter != "1m0s" {
		t.Fatalf("check = %+v, want the role's readiness URL every 2s", got.Check)
	}
	if fake.tokens[0] != "secret-token" {
		t.Fatalf("token header = %q, want the configured token", fake.tokens[0])
	}
}

func TestRegisteredAndDeregisterFollowTheAgent(t *testing.T) {
	_, agent := newFakeAgent(t)
	ctx := context.Background()
	assertRegistered(t, agent, false)
	if err := agent.Register(ctx, searchOnNodeA); err != nil {
		t.Fatalf("Register: %v", err)
	}
	assertRegistered(t, agent, true)
	for range 2 {
		if err := agent.Deregister(ctx, searchOnNodeA.ID()); err != nil {
			t.Fatalf("Deregister: %v", err)
		}
	}
	assertRegistered(t, agent, false)
}

func TestUnreachableAgentIsAnError(t *testing.T) {
	agent, err := NewAgent("http://127.0.0.1:1", "")
	if err != nil {
		t.Fatalf("NewAgent: %v", err)
	}
	if _, err := agent.Registered(context.Background(), "boogle-search-node-a"); err == nil {
		t.Fatal("Registered against a closed port succeeded, want an error")
	}
}

func TestNewAgentRejectsAddressesWithoutScheme(t *testing.T) {
	for _, address := range []string{"localhost:8500", "", "ftp://consul:8500"} {
		if _, err := NewAgent(address, ""); err == nil {
			t.Errorf("NewAgent(%q) succeeded, want an error", address)
		}
	}
}

func assertRegistered(t *testing.T, agent Agent, want bool) {
	t.Helper()
	got, err := agent.Registered(context.Background(), searchOnNodeA.ID())
	if err != nil || got != want {
		t.Fatalf("Registered = %v, %v; want %v", got, err, want)
	}
}
