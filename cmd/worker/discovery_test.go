package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseAdvertise(t *testing.T) {
	cases := []struct {
		setting  string
		wantHost string
		wantPort int
		wantErr  bool
	}{
		{setting: "192.168.1.20:7003", wantHost: "192.168.1.20", wantPort: 7003},
		{setting: "lab-pc-3:7000", wantHost: "lab-pc-3", wantPort: 7000},
		{setting: "0.0.0.0:7003", wantErr: true},
		{setting: "192.168.1.20", wantErr: true},
		{setting: "192.168.1.20:0", wantErr: true},
		{setting: "192.168.1.20:http", wantErr: true},
	}
	for _, testCase := range cases {
		got, err := parseAdvertise(testCase.setting)
		if testCase.wantErr {
			if err == nil {
				t.Errorf("parseAdvertise(%q) = %+v, want an error", testCase.setting, got)
			}
			continue
		}
		if err != nil || got.host != testCase.wantHost || got.port != testCase.wantPort {
			t.Errorf("parseAdvertise(%q) = %+v, %v; want %s:%d", testCase.setting, got, err, testCase.wantHost, testCase.wantPort)
		}
	}
}

func TestDiscoveryNeedsAnAdvertisedAddress(t *testing.T) {
	if _, err := parseConfig([]string{"-consul", "http://localhost:8500"}); !errors.Is(err, errNoAdvertise) {
		t.Fatalf("parseConfig with -consul and no -advertise = %v, want errNoAdvertise", err)
	}
}

func TestEveryRoleIsAnnouncedWithItsOwnReadinessCheck(t *testing.T) {
	config, err := parseConfig([]string{"-roles", "search,indexing", "-node", "lab-pc-3"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	instances := instancesOf(config, advertisedAddress{host: "10.0.0.7", port: 7000})
	if len(instances) != 2 || instances[0].ID() != "boogle-search-lab-pc-3" || instances[1].ReadyPath != "/health/ready/indexing" {
		t.Fatalf("instances = %+v, want search and indexing on lab-pc-3 with their own readiness paths", instances)
	}
}

func TestResponsesNameTheRequestAndTheNode(t *testing.T) {
	handler := withRequestIdentity("lab-pc-3", http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusTeapot)
	}))
	cases := map[string]func(string) bool{
		"gateway-id-42":  func(got string) bool { return got == "gateway-id-42" },
		"":               func(got string) bool { return len(got) == 32 },
		"bad id; drop *": func(got string) bool { return len(got) == 32 },
	}
	for sent, accept := range cases {
		request := httptest.NewRequest(http.MethodGet, "/search?q=whale", nil)
		request.Header.Set(requestIDHeader, sent)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if got := recorder.Header().Get(requestIDHeader); !accept(got) {
			t.Errorf("sent X-Request-ID %q, answered %q", sent, got)
		}
		if recorder.Header().Get(servedByHeader) != "lab-pc-3" || recorder.Code != http.StatusTeapot {
			t.Errorf("X-Served-By = %q, status %d; want lab-pc-3 and the handler's status", recorder.Header().Get(servedByHeader), recorder.Code)
		}
	}
}

func TestWorkerAnswersHealthProbesForItsRolesOnly(t *testing.T) {
	datamartTestStart(t)
	router := mountedWorker(t, "-roles", "search,indexing").router

	assertStatus(t, router, "/health/live", "", http.StatusOK)
	assertStatus(t, router, "/health/ready", "", http.StatusOK)
	assertStatus(t, router, "/health/ready/search", "", http.StatusOK)
	assertStatus(t, router, "/health/ready/indexing", "", http.StatusOK)
	assertStatus(t, router, "/health/ready/ingestion", "", http.StatusNotFound)
}
