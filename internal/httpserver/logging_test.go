package httpserver

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogRequests(t *testing.T) {
	for _, tc := range []struct {
		name   string
		handle func(http.ResponseWriter)
		want   int
	}{
		{"empty", func(http.ResponseWriter) {}, 200},
		{"implicit", func(w http.ResponseWriter) { _, _ = w.Write([]byte("ok")); w.WriteHeader(500) }, 200},
		{"explicit", func(w http.ResponseWriter) { w.WriteHeader(201); _, _ = w.Write([]byte("created")) }, 201},
		{"first status wins", func(w http.ResponseWriter) { w.WriteHeader(401); w.WriteHeader(403) }, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			next := http.NewServeMux()
			next.HandleFunc("POST /applications", func(w http.ResponseWriter, r *http.Request) { tc.handle(w) })
			req := httptest.NewRequest(http.MethodPost, "/applications?token=query-secret", strings.NewReader("body-secret"))
			req.Header.Set("Authorization", "Bearer header-secret")
			rec := httptest.NewRecorder()
			logRequests(next, logger).ServeHTTP(rec, req)
			for _, sensitive := range []string{"authorization", "header-secret", "query-secret", "body-secret"} {
				if strings.Contains(strings.ToLower(logs.String()), sensitive) {
					t.Errorf("log contains %q", sensitive)
				}
			}
			var entry struct {
				Method, Path string
				Status       int
				Duration     *int64
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if entry.Method != "POST" || entry.Path != "/applications" || entry.Status != tc.want || rec.Code != tc.want || entry.Duration == nil || *entry.Duration < 0 {
				t.Fatalf("response %d, log %s", rec.Code, logs.String())
			}
		})
	}
}

func TestLogRequestsOmitsPathValues(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /applications/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /files/{id}/", func(w http.ResponseWriter, r *http.Request) {})

	for _, tc := range []struct {
		method, target, path string
	}{
		{"GET", "/applications/private-id", "/applications/{id}"},
		{"HEAD", "/applications/private-id", "/applications/{id}"},
		{"GET", "/unknown/private-id", "<unmatched>"},
		{"POST", "/applications/private-id", "<unmatched>"},
		{"GET", "/files/private-id", "/files/{id}/"},
	} {
		t.Run(tc.method+" "+tc.target, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			rec := httptest.NewRecorder()
			logRequests(mux, logger).ServeHTTP(rec, httptest.NewRequest(tc.method, tc.target, nil))

			// Compare with the mux directly as redirect status codes vary by Go version.
			want := httptest.NewRecorder()
			direct := httptest.NewRequest(tc.method, tc.target, nil)
			mux.ServeHTTP(want, direct)
			// Older Go releases may report the redirect URL instead of the route.
			if want.Code >= 300 && want.Code < 400 && direct.Pattern != "GET /files/{id}/" {
				tc.path = "<unmatched>"
			}

			var entry struct {
				Path   string
				Status int
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logs.String(), "private-id") || entry.Path != tc.path ||
				entry.Status != want.Code || rec.Code != want.Code {
				t.Fatalf("response %d, log %s", rec.Code, logs.String())
			}
		})
	}
}
