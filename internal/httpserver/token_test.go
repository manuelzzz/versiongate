package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/token"
)

func TestTokenEndpoints(t *testing.T) {
	newServer := func() (http.Handler, *fakeTokenRepository) {
		tokens := newFakeTokenRepository()
		srv := New(Dependencies{Tokens: tokens})
		return srv, tokens
	}

	t.Run("GET /tokens requires authentication", func(t *testing.T) {
		srv, _ := newServer()
		req := httptest.NewRequest(http.MethodGet, "/tokens", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("GET /tokens lists only the caller Project's token metadata", func(t *testing.T) {
		srv, tokens := newServer()
		_, rawA1, err := token.Issue(context.Background(), tokens, project.ID("project-a"))
		if err != nil {
			t.Fatalf("setup Issue(a1) failed: %v", err)
		}
		_, _, err = token.Issue(context.Background(), tokens, project.ID("project-a"))
		if err != nil {
			t.Fatalf("setup Issue(a2) failed: %v", err)
		}
		_, _, err = token.Issue(context.Background(), tokens, project.ID("project-b"))
		if err != nil {
			t.Fatalf("setup Issue(b1) failed: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/tokens", nil)
		req.Header.Set("Authorization", "Bearer "+rawA1)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body = %s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), rawA1) || strings.Contains(rec.Body.String(), "vg_") {
			t.Fatalf("response leaked raw token material: %s", rec.Body.String())
		}

		var got listTokensResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if len(got.Tokens) != 2 {
			t.Fatalf("len(tokens) = %d, want 2", len(got.Tokens))
		}
		for _, tok := range got.Tokens {
			if tok.ProjectID != "project-a" {
				t.Fatalf("returned token for %s, want project-a", tok.ProjectID)
			}
		}
	})

	t.Run("POST /tokens/{id}/revoke requires authentication", func(t *testing.T) {
		srv, _ := newServer()
		req := httptest.NewRequest(http.MethodPost, "/tokens/tok-1/revoke", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("revokes immediately, is idempotent, and leaves sibling tokens active", func(t *testing.T) {
		srv, tokens := newServer()
		t1, raw1, err := token.Issue(context.Background(), tokens, project.ID("project-a"))
		if err != nil {
			t.Fatalf("setup Issue(t1) failed: %v", err)
		}
		_, raw2, err := token.Issue(context.Background(), tokens, project.ID("project-a"))
		if err != nil {
			t.Fatalf("setup Issue(t2) failed: %v", err)
		}

		// Revoke t1 using t2.
		req := httptest.NewRequest(http.MethodPost, "/tokens/"+string(t1.ID)+"/revoke", nil)
		req.Header.Set("Authorization", "Bearer "+raw2)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("revoke status = %d, want 200, body = %s", rec.Code, rec.Body.String())
		}
		var first tokenResponse
		if err := json.NewDecoder(rec.Body).Decode(&first); err != nil {
			t.Fatalf("decode revoke response: %v", err)
		}
		if first.RevokedAt == nil {
			t.Fatal("revoked_at is nil, want timestamp")
		}

		// Repeat revoke: idempotent, preserves revoked_at.
		req2 := httptest.NewRequest(http.MethodPost, "/tokens/"+string(t1.ID)+"/revoke", nil)
		req2.Header.Set("Authorization", "Bearer "+raw2)
		rec2 := httptest.NewRecorder()
		srv.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusOK {
			t.Fatalf("second revoke status = %d, want 200", rec2.Code)
		}
		var second tokenResponse
		if err := json.NewDecoder(rec2.Body).Decode(&second); err != nil {
			t.Fatalf("decode second revoke response: %v", err)
		}
		if second.RevokedAt == nil || !second.RevokedAt.Equal(*first.RevokedAt) {
			t.Fatalf("revoked_at changed: %v -> %v", first.RevokedAt, second.RevokedAt)
		}

		// Revoked token t1 is rejected on the very next request.
		checkRevoked := httptest.NewRequest(http.MethodGet, "/tokens", nil)
		checkRevoked.Header.Set("Authorization", "Bearer "+raw1)
		recRevoked := httptest.NewRecorder()
		srv.ServeHTTP(recRevoked, checkRevoked)
		if recRevoked.Code != http.StatusUnauthorized {
			t.Fatalf("revoked token status = %d, want 401", recRevoked.Code)
		}

		// Sibling token t2 remains active.
		checkSibling := httptest.NewRequest(http.MethodGet, "/tokens", nil)
		checkSibling.Header.Set("Authorization", "Bearer "+raw2)
		recSibling := httptest.NewRecorder()
		srv.ServeHTTP(recSibling, checkSibling)
		if recSibling.Code != http.StatusOK {
			t.Fatalf("sibling token status = %d, want 200", recSibling.Code)
		}
	})

	t.Run("unknown token or cross-project token returns 404", func(t *testing.T) {
		srv, tokens := newServer()
		_, rawA, err := token.Issue(context.Background(), tokens, project.ID("project-a"))
		if err != nil {
			t.Fatalf("setup Issue(a) failed: %v", err)
		}
		tB, rawB, err := token.Issue(context.Background(), tokens, project.ID("project-b"))
		if err != nil {
			t.Fatalf("setup Issue(b) failed: %v", err)
		}

		// Unknown token ID.
		req1 := httptest.NewRequest(http.MethodPost, "/tokens/missing/revoke", nil)
		req1.Header.Set("Authorization", "Bearer "+rawA)
		rec1 := httptest.NewRecorder()
		srv.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusNotFound {
			t.Fatalf("unknown token status = %d, want 404", rec1.Code)
		}

		// Cross-project token ID.
		req2 := httptest.NewRequest(http.MethodPost, "/tokens/"+string(tB.ID)+"/revoke", nil)
		req2.Header.Set("Authorization", "Bearer "+rawA)
		rec2 := httptest.NewRecorder()
		srv.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusNotFound {
			t.Fatalf("cross-project token status = %d, want 404", rec2.Code)
		}

		// Project B's token must still work.
		checkB := httptest.NewRequest(http.MethodGet, "/tokens", nil)
		checkB.Header.Set("Authorization", "Bearer "+rawB)
		recB := httptest.NewRecorder()
		srv.ServeHTTP(recB, checkB)
		if recB.Code != http.StatusOK {
			t.Fatalf("project B token status = %d, want 200", recB.Code)
		}
	})
}
