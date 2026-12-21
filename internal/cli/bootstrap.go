package cli

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/manuelzzz/versiongate/internal/postgres"
	"github.com/manuelzzz/versiongate/internal/project"
	"github.com/manuelzzz/versiongate/internal/token"
)

type bootstrapResult struct {
	ProjectID   project.ID `json:"project_id"`
	ProjectName string     `json:"project_name"`
	APIToken    string     `json:"api_token"`
}

func bootstrap(ctx context.Context, name string) (bootstrapResult, error) {
	db, err := openDB(ctx)
	if err != nil {
		return bootstrapResult{}, fmt.Errorf("connect: %w", err)
	}
	defer db.Close()

	projects := postgres.NewProjectRepository(db)
	tokens := postgres.NewTokenRepository(db)

	p, err := project.Create(ctx, projects, name)
	if err != nil {
		return bootstrapResult{}, fmt.Errorf("create project: %w", err)
	}

	_, raw, err := token.Issue(ctx, tokens, p.ID)
	if err != nil {
		return bootstrapResult{}, fmt.Errorf("issue token: %w", err)
	}
	return bootstrapResult{ProjectID: p.ID, ProjectName: p.Name, APIToken: raw}, nil
}

// newBootstrapCommand resolves VersionGate's bootstrap chicken-and-egg
// problem (specs/decisions/bootstrap-mechanism.md): creating a Project
// and its first API Token is itself a write operation, but every write
// operation requires a token to already exist. This command is the one
// operator-invoked entry point that creates both, going through the
// same domain layer (internal/project, internal/token) the HTTP API
// will — it never writes to storage directly.
func newBootstrapCommand(create func(context.Context, string) (bootstrapResult, error)) *cobra.Command {
	var name string
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Create the initial Project and its first API Token",
		RunE: func(cmd *cobra.Command, _ []string) error {
			result, err := create(cmd.Context(), name)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if asJSON {
				return json.NewEncoder(out).Encode(result)
			}
			_, err = fmt.Fprintf(out, "Project created: %s (%s)\n\nAPI Token (save this now — it will not be shown again):\n%s\n",
				result.ProjectName, result.ProjectID, result.APIToken)
			return err
		},
	}

	cmd.Flags().BoolVar(&asJSON, "json", false, "print the Project ID, name and API Token as JSON")
	cmd.Flags().StringVar(&name, "name", "", "name for the initial Project (required)")
	// Only errors if "name" isn't a registered flag, which would be a
	// bug in this function itself, not a runtime condition — safe to
	// ignore.
	_ = cmd.MarkFlagRequired("name")

	return cmd
}
