package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	srv := httptest.NewServer(New(Dependencies{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestReadiness(t *testing.T) {
	var dbErr error
	handler := New(Dependencies{Ping: func(ctx context.Context) error {
		if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > 2*time.Second {
			t.Fatal("expected a bounded database probe")
		}
		return dbErr
	}})
	for _, tc := range []struct {
		name, path string
		dbErr      error
		status     int
		body       string
	}{
		{"ready", "/ready", nil, 200, "ok"},
		{"outage", "/ready", errors.New("private database address"), 503, "unavailable"},
		{"still live", "/health", errors.New("offline"), 200, "ok"},
		{"recovered", "/ready", nil, 200, "ok"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dbErr = tc.dbErr
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != `{"status":"`+tc.body+`"}` {
				t.Fatalf("GET %s: got %d %s", tc.path, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestReadyWithoutProbe(t *testing.T) {
	rec := httptest.NewRecorder()
	New(Dependencies{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready without a probe returned %d", rec.Code)
	}
}
