package release

import (
	"context"
	"errors"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/project"
)

// ListAll returns applicationID's complete Release history (active and
// revoked) scoped to projectID, per specs/domain/release.md's
// Auditability section. If applicationID does not exist or belongs to
// a different Project, ErrNotFound is returned so callers cannot probe
// across Project boundaries.
func ListAll(
	ctx context.Context,
	releases Repository,
	applications application.Repository,
	projectID project.ID,
	applicationID application.ID,
) ([]Release, error) {
	if _, err := applications.Get(ctx, projectID, applicationID); err != nil {
		if errors.Is(err, application.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return releases.ListAllByApplication(ctx, applicationID)
}
