package main

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"boogle-engine/internal/health"
	"boogle-engine/internal/logctx"
)

const (
	requestIDHeader = "X-Request-ID"
	servedByHeader  = "X-Served-By"
)

var acceptedRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (recorder *statusRecorder) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

func (recorder *statusRecorder) Unwrap() http.ResponseWriter {
	return recorder.ResponseWriter
}

func withRequestIdentity(node string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		id := requestIDOf(request)
		writer.Header().Set(requestIDHeader, id)
		writer.Header().Set(servedByHeader, node)
		recorder := &statusRecorder{ResponseWriter: writer, status: http.StatusOK}
		started := time.Now()
		request = request.WithContext(logctx.With(request.Context(), "request_id", id))
		next.ServeHTTP(recorder, request)
		if isProbe(request.URL.Path) {
			return
		}
		slog.InfoContext(request.Context(), "[HTTP] request", "method", request.Method, "path", request.URL.Path,
			"status", recorder.status, "duration_ms", time.Since(started).Milliseconds())
	})
}

func requestIDOf(request *http.Request) string {
	if id := request.Header.Get(requestIDHeader); acceptedRequestID.MatchString(id) {
		return id
	}
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	return hex.EncodeToString(random)
}

func isProbe(path string) bool {
	return path == health.LivePath || strings.HasPrefix(path, health.ReadyPath)
}
