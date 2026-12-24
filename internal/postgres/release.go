package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/release"
	"github.com/manuelzzz/versiongate/internal/version"
)

// ReleaseRepository is a PostgreSQL-backed implementation of
// release.Repository. It relies entirely on the database's unique
// constraint on (application_id, major, minor, patch, build_number) to
// detect duplicates — Create makes no separate existence check before
// inserting, so it is safe under concurrent or retried calls.
type ReleaseRepository struct {
	db *sql.DB
}

// NewReleaseRepository builds a ReleaseRepository backed by db.
func NewReleaseRepository(db *sql.DB) *ReleaseRepository {
	return &ReleaseRepository{db: db}
}

func (r *ReleaseRepository) Create(ctx context.Context, applicationID application.ID, v version.Version, buildNumber int, policy release.Policy) (release.Release, error) {
	const query = `
		INSERT INTO releases (application_id, major, minor, patch, build_number, policy)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, application_id, major, minor, patch, build_number, policy, revoked_at, created_at`

	rel, err := scanRelease(r.db.QueryRowContext(ctx, query,
		applicationID, v.Major, v.Minor, v.Patch, buildNumber, string(policy)))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case pgErrUniqueViolation:
				return release.Release{}, release.ErrAlreadyExists
			case pgErrForeignKeyViolation:
				return release.Release{}, release.ErrApplicationNotFound
			}
		}
		return release.Release{}, fmt.Errorf("postgres: create release: %w", err)
	}
	return rel, nil
}

func (r *ReleaseRepository) GetByVersion(ctx context.Context, applicationID application.ID, v version.Version, buildNumber int) (release.Release, error) {
	const query = `
		SELECT id, application_id, major, minor, patch, build_number, policy, revoked_at, created_at
		FROM releases
		WHERE application_id = $1 AND major = $2 AND minor = $3 AND patch = $4 AND build_number = $5`

	rel, err := scanRelease(r.db.QueryRowContext(ctx, query,
		applicationID, v.Major, v.Minor, v.Patch, buildNumber))
	if errors.Is(err, sql.ErrNoRows) {
		return release.Release{}, release.ErrNotFound
	}
	if err != nil {
		return release.Release{}, fmt.Errorf("postgres: get release: %w", err)
	}
	return rel, nil
}

func (r *ReleaseRepository) ListByApplication(ctx context.Context, applicationID application.ID) ([]release.Release, error) {
	const query = `
		SELECT id, application_id, major, minor, patch, build_number, policy, revoked_at, created_at
		FROM releases
		WHERE application_id = $1 AND revoked_at IS NULL`

	rows, err := r.db.QueryContext(ctx, query, applicationID)
	if err != nil {
		return nil, fmt.Errorf("postgres: list releases: %w", err)
	}
	defer rows.Close()

	var releases []release.Release
	for rows.Next() {
		rel, err := scanRelease(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres: list releases: %w", err)
		}
		releases = append(releases, rel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: list releases: %w", err)
	}
	return releases, nil
}

func (r *ReleaseRepository) ListAllByApplication(ctx context.Context, applicationID application.ID) ([]release.Release, error) {
	const query = `
		SELECT id, application_id, major, minor, patch, build_number, policy, revoked_at, created_at
		FROM releases
		WHERE application_id = $1
		ORDER BY major DESC, minor DESC, patch DESC, build_number DESC`

	rows, err := r.db.QueryContext(ctx, query, applicationID)
	if err != nil {
		return nil, fmt.Errorf("postgres: list all releases: %w", err)
	}
	defer rows.Close()

	var releases []release.Release
	for rows.Next() {
		rel, err := scanRelease(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres: list all releases: %w", err)
		}
		releases = append(releases, rel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: list all releases: %w", err)
	}
	return releases, nil
}

func (r *ReleaseRepository) Revoke(ctx context.Context, applicationID application.ID, releaseID release.ID) (release.Release, error) {
	// COALESCE preserves the original revocation time if the Release was
	// already revoked, making repeated calls idempotent.
	const query = `
		UPDATE releases
		SET revoked_at = COALESCE(revoked_at, now())
		WHERE id = $1 AND application_id = $2
		RETURNING id, application_id, major, minor, patch, build_number, policy, revoked_at, created_at`

	rel, err := scanRelease(r.db.QueryRowContext(ctx, query, releaseID, applicationID))
	if errors.Is(err, sql.ErrNoRows) {
		return release.Release{}, release.ErrNotFound
	}
	if err != nil {
		return release.Release{}, fmt.Errorf("postgres: revoke release: %w", err)
	}
	return rel, nil
}

// scanRelease uses rowScanner (defined in application.go) so it can
// serve both a single-row QueryRowContext result and a multi-row
// QueryContext result (see ListByApplication) identically.
func scanRelease(row rowScanner) (release.Release, error) {
	var (
		rel       release.Release
		v         version.Version
		policy    string
		revokedAt sql.NullTime
	)
	err := row.Scan(&rel.ID, &rel.ApplicationID, &v.Major, &v.Minor, &v.Patch, &rel.BuildNumber, &policy, &revokedAt, &rel.CreatedAt)
	if err != nil {
		return release.Release{}, err
	}
	rel.Version = v
	rel.Policy = release.Policy(policy)
	if revokedAt.Valid {
		rel.RevokedAt = &revokedAt.Time
	}
	return rel, nil
}
