package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/manuelzzz/versiongate/internal/postgres"
	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/token"
)

type tokenJSON struct {
	ID        token.ID   `json:"id"`
	ProjectID project.ID `json:"project_id"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

func toTokenJSON(t token.Token) tokenJSON {
	return tokenJSON{
		ID:        t.ID,
		ProjectID: t.ProjectID,
		CreatedAt: t.CreatedAt,
		RevokedAt: t.RevokedAt,
	}
}

func listTokens(ctx context.Context, projectID project.ID) ([]token.Token, error) {
	db, err := openDB(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	defer db.Close()

	return token.ListByProject(ctx, postgres.NewTokenRepository(db), projectID)
}

func revokeToken(ctx context.Context, id token.ID) (token.Token, error) {
	db, err := openDB(ctx)
	if err != nil {
		return token.Token{}, fmt.Errorf("connect: %w", err)
	}
	defer db.Close()

	return token.Revoke(ctx, postgres.NewTokenRepository(db), id)
}

func newTokenCommand(
	listFn func(context.Context, project.ID) ([]token.Token, error),
	revokeFn func(context.Context, token.ID) (token.Token, error),
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Manage Project API Tokens",
	}

	cmd.AddCommand(newTokenListCommand(listFn))
	cmd.AddCommand(newTokenRevokeCommand(revokeFn))
	return cmd
}

func newTokenListCommand(listFn func(context.Context, project.ID) ([]token.Token, error)) *cobra.Command {
	var projectID string
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List API Token metadata for a Project",
		RunE: func(cmd *cobra.Command, _ []string) error {
			tokens, err := listFn(cmd.Context(), project.ID(projectID))
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if asJSON {
				items := make([]tokenJSON, 0, len(tokens))
				for _, t := range tokens {
					items = append(items, toTokenJSON(t))
				}
				return json.NewEncoder(out).Encode(items)
			}

			if len(tokens) == 0 {
				_, err = fmt.Fprintln(out, "No tokens found.")
				return err
			}
			for _, t := range tokens {
				status := "active"
				if t.RevokedAt != nil {
					status = "revoked " + t.RevokedAt.UTC().Format(time.RFC3339)
				}
				if _, err := fmt.Fprintf(out, "%s\t%s\tcreated %s\n",
					t.ID, status, t.CreatedAt.UTC().Format(time.RFC3339)); err != nil {
					return err
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&projectID, "project", "", "Project ID to list tokens for (required)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print token metadata as JSON")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}

func newTokenRevokeCommand(revokeFn func(context.Context, token.ID) (token.Token, error)) *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "revoke <token-id>",
		Short: "Immediately revoke an API Token by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := revokeFn(cmd.Context(), token.ID(args[0]))
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(out).Encode(toTokenJSON(t))
			}

			revokedAt := ""
			if t.RevokedAt != nil {
				revokedAt = t.RevokedAt.UTC().Format(time.RFC3339)
			}
			_, err = fmt.Fprintf(out, "Token revoked: %s (project %s, revoked_at %s)\n",
				t.ID, t.ProjectID, revokedAt)
			return err
		},
	}

	cmd.Flags().BoolVar(&asJSON, "json", false, "print the revoked token metadata as JSON")
	return cmd
}
