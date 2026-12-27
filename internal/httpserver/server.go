package httpserver

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/manuelzzz/versiongate/internal/application"
	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/release"
	"github.com/manuelzzz/versiongate/internal/token"
)

// Dependencies are the services New's routes need. Passed
// explicitly (.rules/architecture.md's Explicit dependencies) rather
// than constructed internally, so httpserver never decides how they're
// backed — that's cmd/server's job.
type Dependencies struct {
	Ping         func(context.Context) error
	Tokens       token.Repository
	Projects     project.Repository
	Applications application.Repository
	Releases     release.Repository
}

func New(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /ready", readyHandler(deps.Ping))
	mux.HandleFunc("GET /openapi.yaml", openAPIHandler)
	mux.HandleFunc("GET /swagger", swaggerHandler)
	mux.HandleFunc("POST /internal/_test-echo", testEchoHandler)

	// Unauthenticated by design (specs/decisions/authentication.md):
	// update-check reads are not gated behind RequireToken.
	mux.HandleFunc("GET /update-check", updateCheckHandler(deps.Applications, deps.Releases, deps.Projects))

	requireToken := RequireToken(deps.Tokens)
	mux.Handle("POST /applications", requireToken(createApplicationHandler(deps.Applications)))
	mux.Handle("GET /applications", requireToken(listApplicationsHandler(deps.Applications)))
	mux.Handle("GET /applications/{id}", requireToken(getApplicationHandler(deps.Applications)))
	mux.Handle("POST /applications/{applicationID}/releases",
		requireToken(publishReleaseHandler(deps.Releases, deps.Applications)))
	mux.Handle("GET /applications/{applicationID}/releases",
		requireToken(listReleasesHandler(deps.Releases, deps.Applications)))
	mux.Handle("POST /applications/{applicationID}/releases/{releaseID}/revoke",
		requireToken(revokeReleaseHandler(deps.Releases, deps.Applications)))
	mux.Handle("GET /tokens", requireToken(listTokensHandler(deps.Tokens)))
	mux.Handle("POST /tokens/{id}/revoke", requireToken(revokeTokenHandler(deps.Tokens)))

	return logRequests(mux, slog.Default())
}
