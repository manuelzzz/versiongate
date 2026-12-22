package release

import (
	"context"
	"testing"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/version"
)

func TestRevoke(t *testing.T) {
	const testProjectID = project.ID("project-1")
	activeApp := application.Application{
		ID:         application.ID("app-1"),
		ProjectID:  testProjectID,
		Identifier: "acme-ios",
		Platform:   application.PlatformIOS,
		Active:     true,
	}
	v1 := version.Version{Major: 1, Minor: 0, Patch: 0}
	v2 := version.Version{Major: 1, Minor: 1, Patch: 0}

	t.Run("revokes an active release and excludes it from ListByApplication", func(t *testing.T) {
		releases := newFakeReleaseRepository()
		apps := newFakeApplicationRepository(activeApp)

		r1, _, err := Publish(context.Background(), releases, apps, testProjectID, activeApp.ID, v1, 1, PolicyOptional)
		if err != nil {
			t.Fatalf("setup Publish(v1) failed: %v", err)
		}
		r2, _, err := Publish(context.Background(), releases, apps, testProjectID, activeApp.ID, v2, 2, PolicyRequired)
		if err != nil {
			t.Fatalf("setup Publish(v2) failed: %v", err)
		}

		revoked, err := Revoke(context.Background(), releases, apps, testProjectID, activeApp.ID, r2.ID)
		if err != nil {
			t.Fatalf("Revoke() failed: %v", err)
		}
		if !revoked.Revoked() {
			t.Fatal("Revoked() = false, want true")
		}

		listed, err := releases.ListByApplication(context.Background(), activeApp.ID)
		if err != nil {
			t.Fatalf("ListByApplication() failed: %v", err)
		}
		if len(listed) != 1 || listed[0].ID != r1.ID {
			t.Fatalf("ListByApplication() = %+v, want only %s", listed, r1.ID)
		}
	})

	t.Run("revoking an already-revoked release is idempotent and preserves timestamp", func(t *testing.T) {
		releases := newFakeReleaseRepository()
		apps := newFakeApplicationRepository(activeApp)

		rel, _, err := Publish(context.Background(), releases, apps, testProjectID, activeApp.ID, v1, 1, PolicyOptional)
		if err != nil {
			t.Fatalf("setup Publish() failed: %v", err)
		}

		first, err := Revoke(context.Background(), releases, apps, testProjectID, activeApp.ID, rel.ID)
		if err != nil {
			t.Fatalf("first Revoke() failed: %v", err)
		}
		second, err := Revoke(context.Background(), releases, apps, testProjectID, activeApp.ID, rel.ID)
		if err != nil {
			t.Fatalf("second Revoke() failed: %v", err)
		}
		if !second.RevokedAt.Equal(*first.RevokedAt) {
			t.Fatalf("RevokedAt changed: %v -> %v", first.RevokedAt, second.RevokedAt)
		}
	})

	t.Run("unknown release returns ErrNotFound", func(t *testing.T) {
		releases := newFakeReleaseRepository()
		apps := newFakeApplicationRepository(activeApp)

		_, err := Revoke(context.Background(), releases, apps, testProjectID, activeApp.ID, ID("missing"))
		if err != ErrNotFound {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})

	t.Run("release under a different project returns ErrNotFound", func(t *testing.T) {
		releases := newFakeReleaseRepository()
		apps := newFakeApplicationRepository(activeApp)

		rel, _, err := Publish(context.Background(), releases, apps, testProjectID, activeApp.ID, v1, 1, PolicyOptional)
		if err != nil {
			t.Fatalf("setup Publish() failed: %v", err)
		}

		_, err = Revoke(context.Background(), releases, apps, project.ID("other-project"), activeApp.ID, rel.ID)
		if err != ErrNotFound {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})
}
