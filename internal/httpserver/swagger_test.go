package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAPIAndSwaggerEndpoints(t *testing.T) {
	srv := New(Dependencies{})

	t.Run("GET /openapi.yaml serves embedded spec without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/yaml") {
			t.Fatalf("Content-Type = %q, want application/yaml", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "openapi: 3.0.3") || !strings.Contains(body, "/update-check") {
			t.Fatalf("unexpected OpenAPI body: %q", body[:min(len(body), 200)])
		}
	})

	t.Run("GET /swagger serves Swagger UI HTML without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/swagger", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("Content-Type = %q, want text/html", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "/openapi.yaml") || !strings.Contains(body, "SwaggerUIBundle") {
			t.Fatalf("unexpected Swagger HTML body: %s", body)
		}
	})
}
