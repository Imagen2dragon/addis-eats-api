package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func TestRecoverPanic(t *testing.T) {
	app := &application{logger: newDiscardLogger()}

	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]int
		m["boom"] = 1
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)

	app.recoverPanic(boom).ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want 500", rr.Code)
	}
	if rr.Header().Get("Connection") != "close" {
		t.Fatalf("expected Connection: close header, got %q", rr.Header().Get("Connection"))
	}
}

func TestSecureHeaders(t *testing.T) {
	app := &application{logger: newDiscardLogger()}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/dishes", nil)

	app.secureHeaders(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options = %q, want DENY", got)
	}
}

func TestEnableCORS(t *testing.T) {
	app := &application{
		logger: newDiscardLogger(),
		config: config{origins: []string{"http://localhost:3000"}},
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")

	app.enableCORS(next).ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("got %d, want 204", rr.Code)
	}
}

func TestStructuredLogsShareRequestIDAndSuppressHealthInfo(t *testing.T) {
	var buf bytes.Buffer
	app := &application{
		logger: slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})),
	}

	failHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.serverError(w, r, errors.New("boom"))
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/orders/o-1", nil)
	chain(failHandler, app.requestID, app.logRequest).ServeHTTP(rr, req)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON log lines (error + request completed), got %d:\n%s", len(lines), buf.String())
	}

	var first, second map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("line 0 invalid JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("line 1 invalid JSON: %v", err)
	}
	if first["request_id"] == "" || first["request_id"] != second["request_id"] {
		t.Fatalf("expected matching request_id across lines: %v vs %v", first["request_id"], second["request_id"])
	}

	buf.Reset()
	healthReq := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	chain(http.HandlerFunc(app.health), app.requestID, app.logRequest).ServeHTTP(httptest.NewRecorder(), healthReq)
	if buf.Len() != 0 {
		t.Fatalf("expected no Info log output for /v1/health, got %q", buf.String())
	}
}
