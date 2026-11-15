package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func passing(detail string) Probe {
	return func(context.Context) (string, error) { return detail, nil }
}

func failing(message string) Probe {
	return func(context.Context) (string, error) { return "", errors.New(message) }
}

func newRouter(t *testing.T, handler *Handler) *http.ServeMux {
	t.Helper()
	router := http.NewServeMux()
	handler.Register(router)
	return router
}

func probe(t *testing.T, router http.Handler, target string) (int, Report) {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	var report Report
	if recorder.Code != http.StatusNotFound {
		if err := json.Unmarshal(recorder.Body.Bytes(), &report); err != nil {
			t.Fatalf("GET %s: decode %q: %v", target, recorder.Body.String(), err)
		}
	}
	return recorder.Code, report
}

func TestReadinessIsPerRole(t *testing.T) {
	handler := NewHandler("node-a", DefaultProbeBudget)
	mustAdd(t, handler, "search", Check{Name: "datamart", Probe: passing("")}, Check{Name: "published_index", Probe: passing("version 3")})
	mustAdd(t, handler, "ingestion", Check{Name: "datamart", Probe: passing("")}, Check{Name: "book_store", Probe: failing("bucket unreachable")})
	router := newRouter(t, handler)

	cases := map[string]int{
		ReadyPathPrefix + "search":    http.StatusOK,
		ReadyPathPrefix + "ingestion": http.StatusServiceUnavailable,
		ReadyPath:                     http.StatusServiceUnavailable,
		ReadyPathPrefix + "indexing":  http.StatusNotFound,
		LivePath:                      http.StatusOK,
	}
	for target, want := range cases {
		if got, _ := probe(t, router, target); got != want {
			t.Errorf("GET %s = %d, want %d", target, got, want)
		}
	}
}

func TestReadinessReportsEveryCheckOnce(t *testing.T) {
	handler := NewHandler("node-a", DefaultProbeBudget)
	mustAdd(t, handler, "search", Check{Name: "datamart", Probe: passing("")}, Check{Name: "published_index", Probe: passing("version 3")})
	mustAdd(t, handler, "indexing", Check{Name: "datamart", Probe: passing("")}, Check{Name: "book_store", Probe: failing("down")})

	_, report := probe(t, newRouter(t, handler), ReadyPath)
	if report.Status != "not_ready" || report.Node != "node-a" || len(report.Checks) != 3 {
		t.Fatalf("report = %+v, want not_ready on node-a with 3 distinct checks", report)
	}
	if report.Checks[1].Detail != "version 3" || report.Checks[2].Error != "down" {
		t.Fatalf("checks = %+v, want the detail and the error of each probe", report.Checks)
	}
}

func TestDrainTurnsReadinessOffButKeepsLiveness(t *testing.T) {
	handler := NewHandler("node-a", DefaultProbeBudget)
	mustAdd(t, handler, "search", Check{Name: "datamart", Probe: passing("")})
	router := newRouter(t, handler)
	handler.Drain()

	if code, report := probe(t, router, ReadyPathPrefix+"search"); code != http.StatusServiceUnavailable || report.Status != "draining" {
		t.Fatalf("ready after Drain = %d %q, want 503 draining", code, report.Status)
	}
	if code, _ := probe(t, router, LivePath); code != http.StatusOK {
		t.Fatalf("live after Drain = %d, want 200", code)
	}
}

func TestSlowProbeFailsWithinTheBudget(t *testing.T) {
	handler := NewHandler("node-a", 20*time.Millisecond)
	slow := func(ctx context.Context) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}
	mustAdd(t, handler, "search", Check{Name: "datamart", Probe: slow})

	started := time.Now()
	code, _ := probe(t, newRouter(t, handler), ReadyPathPrefix+"search")
	if code != http.StatusServiceUnavailable || time.Since(started) > time.Second {
		t.Fatalf("slow probe answered %d after %s, want 503 within the budget", code, time.Since(started))
	}
}

func TestCheckWithoutProbeIsRejected(t *testing.T) {
	if err := NewHandler("node-a", DefaultProbeBudget).Add("search", Check{Name: "datamart"}); !errors.Is(err, ErrNoProbe) {
		t.Fatalf("Add without a probe = %v, want ErrNoProbe", err)
	}
}

func mustAdd(t *testing.T, handler *Handler, role string, checks ...Check) {
	t.Helper()
	if err := handler.Add(role, checks...); err != nil {
		t.Fatalf("Add(%s): %v", role, err)
	}
}
