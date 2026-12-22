package release

import (
	"context"
	"errors"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/project"
)

// Revoke immediately excludes the Release identified by (applicationID,
// releaseID) from update policy evaluation without deleting its
// historical record (specs/domain/release.md).
//
// Revocation is scoped to projectID: if applicationID does not exist or
// belongs to a different Project, ErrNotFound is returned so callers
// cannot probe across Project boundaries. Revoking an already-revoked
// Release is idempotent and preserves the original RevokedAt timestamp.
func Revoke(
	ctx context.Context,
	releases Repository,
	applications application.Repository,
	projectID project.ID,
	applicationID application.ID,
	releaseID ID,
) (Release, error) {
	_, err := applications.Get(ctx, projectID, applicationID)
	if err != nil {
		if errors.Is(err, application.ErrNotFound) {
			return Release{}, ErrNotFound
		}
		return Release{}, err
	}

	return releases.Revoke(ctx, applicationID, releaseID)
}
