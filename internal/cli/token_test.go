package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/token"
)

func TestTokenListCommand(t *testing.T) {
	created := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	revoked := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)

	sample := []token.Token{
		{ID: "tok-1", ProjectID: "proj-1", CreatedAt: created},
		{ID: "tok-2", ProjectID: "proj-1", CreatedAt: created, RevokedAt: &revoked},
	}

	run := func(t *testing.T, items []token.Token, args ...string) (string, error) {
		t.Helper()
		cmd := newTokenCommand(
			func(_ context.Context, projectID project.ID) ([]token.Token, error) {
				if projectID != "proj-1" {
					t.Fatalf("projectID = %q, want proj-1", projectID)
				}
				return items, nil
			},
			nil,
		)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(append([]string{"list"}, args...))
		err := cmd.Execute()
		return out.String(), err
	}

	t.Run("default text output", func(t *testing.T) {
		out, err := run(t, sample, "--project", "proj-1")
		if err != nil {
			t.Fatalf("Execute() failed: %v", err)
		}
		if !strings.Contains(out, "tok-1\tactive\tcreated 2026-01-01T10:00:00Z") {
			t.Fatalf("missing active token in output: %q", out)
		}
		if !strings.Contains(out, "tok-2\trevoked 2026-01-02T12:00:00Z") {
			t.Fatalf("missing revoked token in output: %q", out)
		}
	})

	t.Run("json output", func(t *testing.T) {
		out, err := run(t, sample, "--project", "proj-1", "--json")
		if err != nil {
			t.Fatalf("Execute() failed: %v", err)
		}
		var got []tokenJSON
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("decode JSON: %v", err)
		}
		if len(got) != 2 || got[0].ID != "tok-1" || got[1].RevokedAt == nil {
			t.Fatalf("unexpected JSON: %+v", got)
		}
	})

	t.Run("missing --project flag fails before connecting", func(t *testing.T) {
		cmd := newTokenCommand(nil, nil)
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{"list"})
		if err := cmd.Execute(); err == nil {
			t.Fatal("Execute() succeeded without --project, want error")
		}
	})
}

func TestTokenRevokeCommand(t *testing.T) {
	created := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	revoked := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)

	run := func(t *testing.T, args ...string) (string, error) {
		t.Helper()
		cmd := newTokenCommand(
			nil,
			func(_ context.Context, id token.ID) (token.Token, error) {
				return token.Token{
					ID:        id,
					ProjectID: "proj-1",
					CreatedAt: created,
					RevokedAt: &revoked,
				}, nil
			},
		)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(append([]string{"revoke"}, args...))
		err := cmd.Execute()
		return out.String(), err
	}

	t.Run("default text output", func(t *testing.T) {
		out, err := run(t, "tok-1")
		if err != nil {
			t.Fatalf("Execute() failed: %v", err)
		}
		want := "Token revoked: tok-1 (project proj-1, revoked_at 2026-01-02T12:00:00Z)\n"
		if out != want {
			t.Fatalf("output = %q, want %q", out, want)
		}
	})

	t.Run("json output", func(t *testing.T) {
		out, err := run(t, "tok-1", "--json")
		if err != nil {
			t.Fatalf("Execute() failed: %v", err)
		}
		var got tokenJSON
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("decode JSON: %v", err)
		}
		if got.ID != "tok-1" || got.ProjectID != "proj-1" || got.RevokedAt == nil {
			t.Fatalf("unexpected JSON: %+v", got)
		}
	})

	t.Run("missing token ID argument fails", func(t *testing.T) {
		if _, err := run(t); err == nil {
			t.Fatal("Execute() succeeded without token ID, want error")
		}
	})
}
