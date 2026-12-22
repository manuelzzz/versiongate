package httpserver

import (
	"errors"
	"net/http"
	"time"

	"github.com/manuelzzz/versiongate/internal/token"
)

type tokenResponse struct {
	ID        string     `json:"id"`
	ProjectID string     `json:"project_id"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

type listTokensResponse struct {
	Tokens []tokenResponse `json:"tokens"`
}

func toTokenResponse(t token.Token) tokenResponse {
	return tokenResponse{
		ID:        string(t.ID),
		ProjectID: string(t.ProjectID),
		CreatedAt: t.CreatedAt,
		RevokedAt: t.RevokedAt,
	}
}

func listTokensHandler(tokens token.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, ok := ProjectIDFromContext(r.Context())
		if !ok {
			WriteError(w, CodeInternalError, "missing project scope")
			return
		}

		items, err := token.ListByProject(r.Context(), tokens, projectID)
		if err != nil {
			WriteError(w, CodeInternalError, "internal error")
			return
		}

		resp := listTokensResponse{Tokens: make([]tokenResponse, 0, len(items))}
		for _, t := range items {
			resp.Tokens = append(resp.Tokens, toTokenResponse(t))
		}
		writeJSON(w, http.StatusOK, resp)
	}
}

func revokeTokenHandler(tokens token.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projectID, ok := ProjectIDFromContext(r.Context())
		if !ok {
			WriteError(w, CodeInternalError, "missing project scope")
			return
		}

		id := token.ID(r.PathValue("id"))
		t, err := token.RevokeForProject(r.Context(), tokens, projectID, id)
		if errors.Is(err, token.ErrNotFound) {
			WriteError(w, CodeNotFound, "token not found")
			return
		}
		if err != nil {
			WriteError(w, CodeInternalError, "internal error")
			return
		}

		writeJSON(w, http.StatusOK, toTokenResponse(t))
	}
}
