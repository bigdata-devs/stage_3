package consul

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// PassingInstance is one instance of a service whose checks all pass: its registration ID, the
// node named in its metadata (the Consul node name when it has none) and the address and port it
// advertised.
type PassingInstance struct {
	ID      string
	Node    string
	Address string
	Port    int
}

type healthEntry struct {
	Node struct {
		Node string `json:"Node"`
	} `json:"Node"`
	Service struct {
		ID      string            `json:"ID"`
		Address string            `json:"Address"`
		Port    int               `json:"Port"`
		Meta    map[string]string `json:"Meta"`
	} `json:"Service"`
}

// PassingInstances lists, in ID order, the instances of service whose checks all pass, as the
// cluster's catalog knows them: the same pool the gateway routes to.
func (agent Agent) PassingInstances(ctx context.Context, service string) ([]PassingInstance, error) {
	entries := []healthEntry{}
	path := "/v1/health/service/" + url.PathEscape(service) + "?passing=1"
	if _, err := agent.exchange(ctx, http.MethodGet, path, nil, &entries); err != nil {
		return []PassingInstance{}, err
	}
	instances := make([]PassingInstance, 0, len(entries))
	for _, entry := range entries {
		node := entry.Service.Meta["node"]
		if node == "" {
			node = entry.Node.Node
		}
		instances = append(instances, PassingInstance{ID: entry.Service.ID, Node: node, Address: entry.Service.Address,
			Port: entry.Service.Port})
	}
	slices.SortFunc(instances, func(left, right PassingInstance) int { return strings.Compare(left.ID, right.ID) })
	return instances, nil
}
