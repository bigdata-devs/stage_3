// Package health answers the liveness and readiness probes of a worker. Liveness says the process
// runs; readiness says, per role, whether every dependency that role needs to serve is usable now.
// The service registry routes traffic by readiness (DECISIONS.md #18), so a role whose dependency
// fails leaves the routing pool until the dependency comes back.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync/atomic"
	"time"
)

// LivePath is the liveness endpoint: 200 while the process can answer HTTP.
const LivePath = "/health/live"

// ReadyPathPrefix starts the per-role readiness endpoints, as in /health/ready/search.
const ReadyPathPrefix = "/health/ready/"

// ReadyPath is the readiness endpoint of the whole worker: ready when every role is.
const ReadyPath = "/health/ready"

// DefaultProbeBudget bounds one readiness answer, all probes included; it stays below the 1 s
// timeout the registry gives the check.
const DefaultProbeBudget = 800 * time.Millisecond

// ErrNoProbe means a check was declared without a probe function.
var ErrNoProbe = errors.New("health check without a probe")

// Probe tests one dependency. A nil error means usable; the detail, such as the index version a
// search role would serve, is shown in the readiness answer either way.
type Probe func(ctx context.Context) (string, error)

// Check is one named dependency test.
type Check struct {
	Name  string
	Probe Probe
}

// Result is the outcome of one check inside a readiness answer.
type Result struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Report is the JSON body of a readiness answer.
type Report struct {
	Status string   `json:"status"`
	Node   string   `json:"node"`
	Roles  []string `json:"roles"`
	Checks []Result `json:"checks"`
}

// Handler serves the probes of one worker. Checks are added while the roles are mounted, before
// the server starts; Drain turns every readiness answer into 503 for the rest of the process life.
type Handler struct {
	node     string
	budget   time.Duration
	roles    []string
	checks   map[string][]Check
	draining *atomic.Bool
}

// NewHandler returns a handler without roles for the given node; budget bounds one readiness answer.
func NewHandler(node string, budget time.Duration) *Handler {
	return &Handler{node: node, budget: budget, roles: []string{}, checks: map[string][]Check{}, draining: &atomic.Bool{}}
}

// Add declares the checks a role needs to be ready; a check name repeated within a role is ignored.
func (handler *Handler) Add(role string, checks ...Check) error {
	if !slices.Contains(handler.roles, role) {
		handler.roles = append(handler.roles, role)
	}
	for _, check := range checks {
		if check.Probe == nil {
			return fmt.Errorf("%w: %s", ErrNoProbe, check.Name)
		}
		if !handler.has(role, check.Name) {
			handler.checks[role] = append(handler.checks[role], check)
		}
	}
	return nil
}

func (handler *Handler) has(role, name string) bool {
	return slices.ContainsFunc(handler.checks[role], func(check Check) bool { return check.Name == name })
}

// Drain makes every later readiness answer 503, so the registry stops routing to this worker
// while it shuts down.
func (handler *Handler) Drain() {
	handler.draining.Store(true)
}

// Register mounts GET /health/live, GET /health/ready and GET /health/ready/{role}.
func (handler *Handler) Register(router *http.ServeMux) {
	router.HandleFunc("GET "+LivePath, handler.live)
	router.HandleFunc("GET "+ReadyPath, handler.readyAll)
	router.HandleFunc("GET "+ReadyPathPrefix+"{role}", handler.readyRole)
}

func (handler *Handler) live(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, Report{Status: "live", Node: handler.node, Roles: handler.roles, Checks: []Result{}})
}

func (handler *Handler) readyAll(writer http.ResponseWriter, request *http.Request) {
	handler.answer(request.Context(), writer, handler.roles)
}

func (handler *Handler) readyRole(writer http.ResponseWriter, request *http.Request) {
	role := request.PathValue("role")
	if !slices.Contains(handler.roles, role) {
		http.Error(writer, "this worker does not serve the role "+role, http.StatusNotFound)
		return
	}
	handler.answer(request.Context(), writer, []string{role})
}

func (handler *Handler) answer(ctx context.Context, writer http.ResponseWriter, roles []string) {
	report := handler.evaluate(ctx, roles)
	status := http.StatusOK
	if report.Status != "ready" {
		status = http.StatusServiceUnavailable
	}
	writeJSON(writer, status, report)
}

func (handler *Handler) evaluate(ctx context.Context, roles []string) Report {
	ctx, cancel := context.WithTimeout(ctx, handler.budget)
	defer cancel()
	report := Report{Status: "ready", Node: handler.node, Roles: roles, Checks: []Result{}}
	for _, check := range handler.checksOf(roles) {
		result := run(ctx, check)
		if result.Status != "pass" {
			report.Status = "not_ready"
		}
		report.Checks = append(report.Checks, result)
	}
	if handler.draining.Load() {
		report.Status = "draining"
	}
	return report
}

func (handler *Handler) checksOf(roles []string) []Check {
	selected := []Check{}
	for _, role := range roles {
		for _, check := range handler.checks[role] {
			if !slices.ContainsFunc(selected, func(chosen Check) bool { return chosen.Name == check.Name }) {
				selected = append(selected, check)
			}
		}
	}
	return selected
}

func run(ctx context.Context, check Check) Result {
	detail, err := check.Probe(ctx)
	if err != nil {
		return Result{Name: check.Name, Status: "fail", Detail: detail, Error: err.Error()}
	}
	return Result{Name: check.Name, Status: "pass", Detail: detail}
}

func writeJSON(writer http.ResponseWriter, status int, report Report) {
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(report)
}
