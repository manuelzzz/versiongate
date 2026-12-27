package release

import (
	"context"
	"testing"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/version"
)

func TestListAll(t *testing.T) {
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

	t.Run("returns both active and revoked releases for the owning project", func(t *testing.T) {
		releases := newFakeReleaseRepository()
		apps := newFakeApplicationRepository(activeApp)

		if _, _, err := Publish(context.Background(), releases, apps, testProjectID, activeApp.ID, v1, 1, PolicyOptional); err != nil {
			t.Fatalf("setup Publish(v1) failed: %v", err)
		}
		r2, _, err := Publish(context.Background(), releases, apps, testProjectID, activeApp.ID, v2, 2, PolicyRequired)
		if err != nil {
			t.Fatalf("setup Publish(v2) failed: %v", err)
		}
		if _, err := Revoke(context.Background(), releases, apps, testProjectID, activeApp.ID, r2.ID); err != nil {
			t.Fatalf("setup Revoke(r2) failed: %v", err)
		}

		all, err := ListAll(context.Background(), releases, apps, testProjectID, activeApp.ID)
		if err != nil {
			t.Fatalf("ListAll() failed: %v", err)
		}
		if len(all) != 2 {
			t.Fatalf("len(ListAll()) = %d, want 2", len(all))
		}
	})

	t.Run("cross-project or unknown application returns ErrNotFound", func(t *testing.T) {
		releases := newFakeReleaseRepository()
		apps := newFakeApplicationRepository(activeApp)

		if _, err := ListAll(context.Background(), releases, apps, project.ID("other-project"), activeApp.ID); err != ErrNotFound {
			t.Fatalf("cross-project err = %v, want ErrNotFound", err)
		}
		if _, err := ListAll(context.Background(), releases, apps, testProjectID, application.ID("missing")); err != ErrNotFound {
			t.Fatalf("unknown app err = %v, want ErrNotFound", err)
		}
	})
}
