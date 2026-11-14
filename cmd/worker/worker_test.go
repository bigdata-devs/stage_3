package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"boogle-engine/internal/objectstore"
)

func TestParseRoles(t *testing.T) {
	cases := []struct {
		setting string
		want    roleSet
		wantErr bool
	}{
		{setting: "ingestion,indexing,search", want: roleSet{ingestionRole, indexingRole, searchRole}},
		{setting: " Search , INGESTION ", want: roleSet{searchRole, ingestionRole}},
		{setting: "indexing,indexing", want: roleSet{indexingRole}},
		{setting: "", wantErr: true},
		{setting: " , ", wantErr: true},
		{setting: "crawler", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.setting, func(t *testing.T) {
			got, err := parseRoles(testCase.setting)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("parseRoles(%q) = %v, want an error", testCase.setting, got)
				}
				return
			}
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Fatalf("parseRoles(%q) = %v, %v; want %v", testCase.setting, got, err, testCase.want)
			}
		})
	}
}

func TestWorkerServesOnlyTheRoutesOfItsRoles(t *testing.T) {
	datamartTestStart(t)
	router := mountedWorker(t, "-roles", "ingestion").router

	assertStatus(t, router, "/ingest/list", "", http.StatusOK)
	assertStatus(t, router, "/swagger/ingestion/doc.json", "", http.StatusOK)
	assertStatus(t, router, "/index/status", "", http.StatusNotFound)
	assertStatus(t, router, "/search?q=whale", "", http.StatusNotFound)
	assertStatus(t, router, "/swagger/search/doc.json", "", http.StatusNotFound)
}

func TestWorkerWithEveryRoleServesEveryRoute(t *testing.T) {
	datamartTestStart(t)
	router := mountedWorker(t).router

	for _, target := range []string{
		"/ingest/list", "/index/status", "/search/filters", "/search?q=whale",
		"/swagger/ingestion/doc.json", "/swagger/indexing/doc.json", "/swagger/search/doc.json",
	} {
		assertStatus(t, router, target, "", http.StatusOK)
	}
}

func TestOnlyIngestionAndIndexingPullTasks(t *testing.T) {
	datamartTestStart(t)
	cases := map[string]int{"search": 0, "ingestion": 1, "indexing,search": 1, "ingestion,indexing,search": 2}
	for roles, want := range cases {
		if got := len(mountedWorker(t, "-roles", roles).runners); got != want {
			t.Errorf("roles %s start %d task runners, want %d", roles, got, want)
		}
	}
}

func TestOnlyTheSearchRoutesAnswerCrossOriginBrowsers(t *testing.T) {
	datamartTestStart(t)
	t.Setenv(corsEnvironmentVariable, "https://boogle.example.com")
	router := mountedWorker(t).router

	if origin := assertStatus(t, router, "/search/filters", "https://boogle.example.com", http.StatusOK); origin == "" {
		t.Error("GET /search/filters carries no Access-Control-Allow-Origin for an allowed origin")
	}
	if origin := assertStatus(t, router, "/index/status", "https://boogle.example.com", http.StatusOK); origin != "" {
		t.Errorf("internal GET /index/status answers cross-origin browsers with %q", origin)
	}
}

func TestEveryRoleNeedsTheDatamart(t *testing.T) {
	for _, assigned := range []string{"ingestion", "indexing", "search"} {
		t.Run(assigned, func(t *testing.T) {
			config, err := parseConfig([]string{"-roles", assigned, "-datalake", t.TempDir()})
			if err != nil {
				t.Fatalf("parseConfig: %v", err)
			}
			_, err = mountRoles(config, datamartConnection{})
			if !errors.Is(err, errNoDatamart) {
				t.Fatalf("mountRoles without a datamart = %v, want errNoDatamart", err)
			}
		})
	}
}

func TestWorkerWithAnObjectStoreNeedsItsCredentials(t *testing.T) {
	t.Setenv("OBJECT_STORE_ACCESS_KEY", "")
	t.Setenv("OBJECT_STORE_SECRET_KEY", "")
	config, err := parseConfig([]string{"-roles", "ingestion", "-object-store", "http://localhost:3900"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	_, err = mountRoles(config, datamartConnection{})
	if !errors.Is(err, objectstore.ErrMissingCredentials) {
		t.Fatalf("mountRoles without object store credentials = %v, want ErrMissingCredentials", err)
	}
}

func TestWriteTimeoutCoversTheLongestRole(t *testing.T) {
	cases := []struct {
		roles string
		want  time.Duration
	}{
		{roles: "search", want: searchWriteTimeout},
		{roles: "ingestion,search", want: defaultIngestTimeout + responseMargin},
		{roles: "search,indexing", want: defaultRebuildTimeout + responseMargin},
	}
	for _, testCase := range cases {
		config, err := parseConfig([]string{"-roles", testCase.roles})
		if err != nil {
			t.Fatalf("parseConfig: %v", err)
		}
		if got := writeTimeout(config); got != testCase.want {
			t.Errorf("writeTimeout(%s) = %s, want %s", testCase.roles, got, testCase.want)
		}
	}
}

func mountedWorker(t *testing.T, arguments ...string) *workerParts {
	t.Helper()
	config, err := parseConfig(append(arguments, "-datalake", t.TempDir()))
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	datamart, err := openDatamart()
	if err != nil {
		t.Fatalf("open datamart: %v", err)
	}
	t.Cleanup(datamart.close)
	parts, err := mountRoles(config, datamart)
	if err != nil {
		t.Fatalf("mountRoles: %v", err)
	}
	return parts
}

func assertStatus(t *testing.T, router http.Handler, target string, origin string, want int) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, target, nil)
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != want {
		t.Errorf("GET %s = %d, want %d; body: %s", target, recorder.Code, want, recorder.Body.String())
	}
	return recorder.Header().Get("Access-Control-Allow-Origin")
}
