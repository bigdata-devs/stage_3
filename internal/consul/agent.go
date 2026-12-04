// Package consul registers worker roles in the local Consul agent through its HTTP API
// (DECISIONS.md #18). The agent then runs the HTTP readiness check of every instance and gossips
// the results to the rest of the cluster.
package consul

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"boogle-engine/internal/discovery"
)

// Check timing of every registered instance. A dead instance turns critical after one missed
// interval plus the timeout; one that stays critical is removed after DeregisterAfter.
const (
	CheckInterval   = 2 * time.Second
	CheckTimeout    = time.Second
	DeregisterAfter = time.Minute
)

const requestTimeout = 5 * time.Second

// TokenEnvironmentVariable optionally holds the ACL token sent with every request.
const TokenEnvironmentVariable = "CONSUL_HTTP_TOKEN"

// Agent talks to one Consul agent, normally the one on the worker's own machine.
type Agent struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewAgent returns a client of the agent at address, such as http://localhost:8500.
func NewAgent(address, token string) (Agent, error) {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Agent{}, fmt.Errorf("consul agent address %q: want http(s)://host:port", address)
	}
	return Agent{baseURL: strings.TrimRight(address, "/"), token: token, client: &http.Client{Timeout: requestTimeout}}, nil
}

// Describe names the agent for logs.
func (agent Agent) Describe() string {
	return "consul agent " + agent.baseURL
}

type registration struct {
	ID      string            `json:"ID"`
	Name    string            `json:"Name"`
	Tags    []string          `json:"Tags"`
	Address string            `json:"Address"`
	Port    int               `json:"Port"`
	Meta    map[string]string `json:"Meta"`
	Check   check             `json:"Check"`
}

type check struct {
	CheckID                        string `json:"CheckID"`
	Name                           string `json:"Name"`
	HTTP                           string `json:"HTTP"`
	Method                         string `json:"Method"`
	Interval                       string `json:"Interval"`
	Timeout                        string `json:"Timeout"`
	DeregisterCriticalServiceAfter string `json:"DeregisterCriticalServiceAfter"`
}

func registrationOf(instance discovery.Instance) registration {
	address := net.JoinHostPort(instance.Host, strconv.Itoa(instance.Port))
	return registration{
		ID:      instance.ID(),
		Name:    instance.ServiceName(),
		Tags:    []string{"role:" + instance.Role, "node:" + instance.Node},
		Address: instance.Host,
		Port:    instance.Port,
		Meta:    map[string]string{"node": instance.Node, "roles": instance.Roles},
		Check: check{
			CheckID:                        instance.ID() + "-ready",
			Name:                           "readiness of " + instance.Role + " on " + instance.Node,
			HTTP:                           "http://" + address + instance.ReadyPath,
			Method:                         http.MethodGet,
			Interval:                       CheckInterval.String(),
			Timeout:                        CheckTimeout.String(),
			DeregisterCriticalServiceAfter: DeregisterAfter.String(),
		},
	}
}

// Register adds the instance and its readiness check; a new check starts critical, so the
// instance receives no traffic before its first passing check.
func (agent Agent) Register(ctx context.Context, instance discovery.Instance) error {
	body, err := json.Marshal(registrationOf(instance))
	if err != nil {
		return fmt.Errorf("encode registration of %s: %w", instance.ID(), err)
	}
	_, err = agent.call(ctx, http.MethodPut, "/v1/agent/service/register", body)
	return err
}

// Registered reports whether the agent holds the instance.
func (agent Agent) Registered(ctx context.Context, id string) (bool, error) {
	status, err := agent.call(ctx, http.MethodGet, "/v1/agent/service/"+url.PathEscape(id), nil)
	if status == http.StatusNotFound {
		return false, nil
	}
	return err == nil, err
}

// Deregister removes the instance; an instance the agent does not hold counts as removed.
func (agent Agent) Deregister(ctx context.Context, id string) error {
	status, err := agent.call(ctx, http.MethodPut, "/v1/agent/service/deregister/"+url.PathEscape(id), nil)
	if status == http.StatusNotFound {
		return nil
	}
	return err
}

var errUnexpectedStatus = errors.New("unexpected consul status")

func (agent Agent) call(ctx context.Context, method, path string, body []byte) (int, error) {
	return agent.exchange(ctx, method, path, body, nil)
}

func (agent Agent) exchange(ctx context.Context, method, path string, body []byte, answer any) (int, error) {
	request, err := http.NewRequestWithContext(ctx, method, agent.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	if agent.token != "" {
		request.Header.Set("X-Consul-Token", agent.token)
	}
	response, err := agent.client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return response.StatusCode, fmt.Errorf("%w: %s %s: %d %s", errUnexpectedStatus, method, path, response.StatusCode, bytes.TrimSpace(message))
	}
	if answer == nil {
		_, _ = io.Copy(io.Discard, response.Body)
		return response.StatusCode, nil
	}
	if err := json.NewDecoder(response.Body).Decode(answer); err != nil {
		return response.StatusCode, fmt.Errorf("decode %s %s: %w", method, path, err)
	}
	return response.StatusCode, nil
}
