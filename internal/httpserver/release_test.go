package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/release"
	"github.com/manuelzzz/versiongate/internal/version"
)

// fakeReleaseRepository is an in-memory release.Repository used to
// test the HTTP layer without a database, per .rules/testing.md.
type fakeReleaseRepository struct {
	byKey  map[string]release.Release
	nextID int
}

func newFakeReleaseRepository() *fakeReleaseRepository {
	return &fakeReleaseRepository{byKey: make(map[string]release.Release)}
}

func releaseTestKey(applicationID application.ID, v version.Version, buildNumber int) string {
	return string(applicationID) + "|" + formatVersion(v) + "|" + itoa(buildNumber)
}

func (f *fakeReleaseRepository) Create(_ context.Context, applicationID application.ID, v version.Version, buildNumber int, policy release.Policy) (release.Release, error) {
	key := releaseTestKey(applicationID, v, buildNumber)
	if _, exists := f.byKey[key]; exists {
		return release.Release{}, release.ErrAlreadyExists
	}
	f.nextID++
	r := release.Release{
		ID:            release.ID(itoa(f.nextID)),
		ApplicationID: applicationID,
		Version:       v,
		BuildNumber:   buildNumber,
		Policy:        policy,
	}
	f.byKey[key] = r
	return r, nil
}

func (f *fakeReleaseRepository) GetByVersion(_ context.Context, applicationID application.ID, v version.Version, buildNumber int) (release.Release, error) {
	r, ok := f.byKey[releaseTestKey(applicationID, v, buildNumber)]
	if !ok {
		return release.Release{}, release.ErrNotFound
	}
	return r, nil
}

func (f *fakeReleaseRepository) ListByApplication(_ context.Context, applicationID application.ID) ([]release.Release, error) {
	var releases []release.Release
	for _, r := range f.byKey {
		if r.ApplicationID == applicationID && !r.Revoked() {
			releases = append(releases, r)
		}
	}
	return releases, nil
}

func (f *fakeReleaseRepository) ListAllByApplication(_ context.Context, applicationID application.ID) ([]release.Release, error) {
	var releases []release.Release
	for _, r := range f.byKey {
		if r.ApplicationID == applicationID {
			releases = append(releases, r)
		}
	}
	return releases, nil
}

func (f *fakeReleaseRepository) Revoke(_ context.Context, applicationID application.ID, releaseID release.ID) (release.Release, error) {
	for key, r := range f.byKey {
		if r.ApplicationID == applicationID && r.ID == releaseID {
			if r.RevokedAt == nil {
				now := time.Now()
				r.RevokedAt = &now
				f.byKey[key] = r
			}
			return r, nil
		}
	}
	return release.Release{}, release.ErrNotFound
}

func TestPublishRelease(t *testing.T) {
	newServer := func() (http.Handler, *fakeTokenRepository, *fakeApplicationRepository, *fakeReleaseRepository) {
		tokens := newFakeTokenRepository()
		apps := newFakeApplicationRepository()
		releases := newFakeReleaseRepository()
		srv := New(Dependencies{Tokens: tokens, Applications: apps, Releases: releases})
		return srv, tokens, apps, releases
	}

	publishBody := func(v, policy string, build int) []byte {
		b, _ := json.Marshal(publishReleaseRequest{Version: v, BuildNumber: build, Policy: policy})
		return b
	}

	t.Run("requires a valid Project token", func(t *testing.T) {
		srv, _, _, _ := newServer()
		req := httptest.NewRequest(http.MethodPost, "/applications/x/releases", bytes.NewReader(publishBody("1.0.0", "optional", 1)))
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("publishes a fresh Release as 201", func(t *testing.T) {
		srv, tokens, apps, _ := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup: application.Create() failed: %v", err)
		}

		req := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases", publishBody("1.0.0", "optional", 42))
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		var got releaseResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response body: %v", err)
		}
		if got.Version != "1.0.0" || got.BuildNumber != 42 || got.Policy != "optional" {
			t.Fatalf("unexpected response body: %+v", got)
		}
	})

	t.Run("an identical retry is a 200 no-op, not a 201", func(t *testing.T) {
		srv, tokens, apps, _ := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup: application.Create() failed: %v", err)
		}
		body := publishBody("1.0.0", "optional", 42)

		first := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost, "/applications/"+string(a.ID)+"/releases", body)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, first)
		if rec.Code != http.StatusCreated {
			t.Fatalf("setup: first publish status = %d, want %d", rec.Code, http.StatusCreated)
		}

		second := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost, "/applications/"+string(a.ID)+"/releases", body)
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, second)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (idempotent no-op)", rec.Code, http.StatusOK)
		}
	})

	t.Run("a same-version-and-build different-policy request is a conflict", func(t *testing.T) {
		srv, tokens, apps, _ := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup: application.Create() failed: %v", err)
		}

		first := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases", publishBody("1.0.0", "optional", 42))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, first)
		if rec.Code != http.StatusCreated {
			t.Fatalf("setup: first publish status = %d, want %d", rec.Code, http.StatusCreated)
		}

		second := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases", publishBody("1.0.0", "required", 42))
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, second)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
		var got errorEnvelope
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response body: %v", err)
		}
		if got.Error.Code != CodeConflict {
			t.Fatalf("Error.Code = %q, want %q", got.Error.Code, CodeConflict)
		}
	})

	t.Run("a malformed version is a validation error", func(t *testing.T) {
		srv, tokens, apps, _ := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup: application.Create() failed: %v", err)
		}

		req := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases", publishBody("1.10", "optional", 1))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("an invalid policy is a validation error", func(t *testing.T) {
		srv, tokens, apps, _ := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup: application.Create() failed: %v", err)
		}

		req := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases", publishBody("1.0.0", "mandatory", 1))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("a token from a different Project cannot publish to this Application", func(t *testing.T) {
		srv, tokens, apps, _ := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup: application.Create() failed: %v", err)
		}

		req := newAuthedRequest(t, tokens, project.ID("project-b"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases", publishBody("1.0.0", "optional", 1))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d (validation_error, per release-publishing.md's unknown-Application rule)", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestRevokeRelease(t *testing.T) {
	newServer := func() (http.Handler, *fakeTokenRepository, *fakeApplicationRepository, *fakeReleaseRepository) {
		tokens := newFakeTokenRepository()
		apps := newFakeApplicationRepository()
		releases := newFakeReleaseRepository()
		projects := newFakeProjectRepository()
		projects.put(project.Project{ID: project.ID("project-a"), Name: "Project A", Active: true})
		srv := New(Dependencies{Tokens: tokens, Projects: projects, Applications: apps, Releases: releases})
		return srv, tokens, apps, releases
	}

	publish := func(t *testing.T, releases release.Repository, appID application.ID, v version.Version, build int, policy release.Policy) release.Release {
		t.Helper()
		rel, err := releases.Create(context.Background(), appID, v, build, policy)
		if err != nil {
			t.Fatalf("setup Create() failed: %v", err)
		}
		return rel
	}

	t.Run("requires a valid Project token", func(t *testing.T) {
		srv, _, _, _ := newServer()
		req := httptest.NewRequest(http.MethodPost, "/applications/app-1/releases/rel-1/revoke", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("revokes an active Release idempotently and excludes it from update-check", func(t *testing.T) {
		srv, tokens, apps, releases := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup application.Create() failed: %v", err)
		}
		publish(t, releases, a.ID, version.Version{Major: 1, Minor: 1, Patch: 0}, 110, release.PolicyOptional)
		r2 := publish(t, releases, a.ID, version.Version{Major: 1, Minor: 2, Patch: 0}, 120, release.PolicyRequired)

		// Before revocation: 1.0.0 sees required 1.2.0.
		checkReq := httptest.NewRequest(http.MethodGet, "/update-check?application_identifier=acme-ios&version=1.0.0", nil)
		checkRec := httptest.NewRecorder()
		srv.ServeHTTP(checkRec, checkReq)
		if checkRec.Code != http.StatusOK {
			t.Fatalf("update-check status = %d, want 200", checkRec.Code)
		}
		var before updateCheckResponse
		if err := json.NewDecoder(checkRec.Body).Decode(&before); err != nil {
			t.Fatalf("decode update-check: %v", err)
		}
		if before.Action != "required" || before.LatestRelease == nil || before.LatestRelease.Version != "1.2.0" {
			t.Fatalf("before revoke = %+v, want required / 1.2.0", before)
		}

		// Revoke 1.2.0.
		revokePath := "/applications/" + string(a.ID) + "/releases/" + string(r2.ID) + "/revoke"
		req := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost, revokePath, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("revoke status = %d, want 200, body = %s", rec.Code, rec.Body.String())
		}
		var first releaseResponse
		if err := json.NewDecoder(rec.Body).Decode(&first); err != nil {
			t.Fatalf("decode revoke response: %v", err)
		}
		if first.RevokedAt == nil {
			t.Fatal("revoked_at is nil, want timestamp")
		}

		// Repeat revoke: idempotent, preserves revoked_at.
		req2 := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost, revokePath, nil)
		rec2 := httptest.NewRecorder()
		srv.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusOK {
			t.Fatalf("second revoke status = %d, want 200", rec2.Code)
		}
		var second releaseResponse
		if err := json.NewDecoder(rec2.Body).Decode(&second); err != nil {
			t.Fatalf("decode second revoke response: %v", err)
		}
		if second.RevokedAt == nil || !second.RevokedAt.Equal(*first.RevokedAt) {
			t.Fatalf("revoked_at changed: %v -> %v", first.RevokedAt, second.RevokedAt)
		}

		// After revocation: 1.0.0 sees optional 1.1.0.
		checkRec2 := httptest.NewRecorder()
		srv.ServeHTTP(checkRec2, httptest.NewRequest(http.MethodGet, "/update-check?application_identifier=acme-ios&version=1.0.0", nil))
		var after updateCheckResponse
		if err := json.NewDecoder(checkRec2.Body).Decode(&after); err != nil {
			t.Fatalf("decode update-check after: %v", err)
		}
		if after.Action != "optional" || after.LatestRelease == nil || after.LatestRelease.Version != "1.1.0" {
			t.Fatalf("after revoke = %+v, want optional / 1.1.0", after)
		}
	})

	t.Run("unknown release or cross-project application returns 404", func(t *testing.T) {
		srv, tokens, apps, releases := newServer()
		a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
		if err != nil {
			t.Fatalf("setup application.Create() failed: %v", err)
		}
		rel := publish(t, releases, a.ID, version.Version{Major: 1, Minor: 0, Patch: 0}, 1, release.PolicyOptional)

		// Unknown release ID
		req1 := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases/missing/revoke", nil)
		rec1 := httptest.NewRecorder()
		srv.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusNotFound {
			t.Fatalf("unknown release status = %d, want 404", rec1.Code)
		}

		// Cross-project token
		req2 := newAuthedRequest(t, tokens, project.ID("project-b"), http.MethodPost,
			"/applications/"+string(a.ID)+"/releases/"+string(rel.ID)+"/revoke", nil)
		rec2 := httptest.NewRecorder()
		srv.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusNotFound {
			t.Fatalf("cross-project status = %d, want 404", rec2.Code)
		}
	})
}

func TestListReleases(t *testing.T) {
	tokens := newFakeTokenRepository()
	apps := newFakeApplicationRepository()
	releases := newFakeReleaseRepository()
	srv := New(Dependencies{Tokens: tokens, Applications: apps, Releases: releases})

	a, err := application.Create(context.Background(), apps, project.ID("project-a"), "acme-ios", "Acme iOS", application.PlatformIOS)
	if err != nil {
		t.Fatalf("setup application.Create() failed: %v", err)
	}

	t.Run("requires a valid Project token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/applications/"+string(a.ID)+"/releases", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("returns empty array when Application has no Releases", func(t *testing.T) {
		req := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodGet, "/applications/"+string(a.ID)+"/releases", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var got listReleasesResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if got.Releases == nil || len(got.Releases) != 0 {
			t.Fatalf("got = %+v, want non-nil empty slice", got.Releases)
		}
	})

	t.Run("returns both active and revoked Releases with revoked_at visible", func(t *testing.T) {
		if _, err := releases.Create(context.Background(), a.ID, version.Version{Major: 1, Minor: 0, Patch: 0}, 1, release.PolicyOptional); err != nil {
			t.Fatalf("setup Create(v1) failed: %v", err)
		}
		r2, err := releases.Create(context.Background(), a.ID, version.Version{Major: 1, Minor: 1, Patch: 0}, 2, release.PolicyRequired)
		if err != nil {
			t.Fatalf("setup Create(v2) failed: %v", err)
		}
		if _, err := releases.Revoke(context.Background(), a.ID, r2.ID); err != nil {
			t.Fatalf("setup Revoke(r2) failed: %v", err)
		}

		req := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodGet, "/applications/"+string(a.ID)+"/releases", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var got listReleasesResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(got.Releases) != 2 {
			t.Fatalf("len(releases) = %d, want 2", len(got.Releases))
		}
		var sawRevoked bool
		for _, r := range got.Releases {
			if r.ID == string(r2.ID) && r.RevokedAt != nil {
				sawRevoked = true
			}
		}
		if !sawRevoked {
			t.Fatalf("expected revoked release %s with revoked_at in %+v", r2.ID, got.Releases)
		}
	})

	t.Run("unknown or cross-project Application returns 404", func(t *testing.T) {
		req1 := newAuthedRequest(t, tokens, project.ID("project-a"), http.MethodGet, "/applications/missing/releases", nil)
		rec1 := httptest.NewRecorder()
		srv.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusNotFound {
			t.Fatalf("unknown app status = %d, want 404", rec1.Code)
		}

		req2 := newAuthedRequest(t, tokens, project.ID("project-b"), http.MethodGet, "/applications/"+string(a.ID)+"/releases", nil)
		rec2 := httptest.NewRecorder()
		srv.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusNotFound {
			t.Fatalf("cross-project status = %d, want 404", rec2.Code)
		}
	})
}
