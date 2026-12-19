package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"strings"
	"testing"
)

func TestBootstrapCommand_Output(t *testing.T) {
	const name = "Acme \"Dev\""
	run := func(t *testing.T, flags ...string) []byte {
		t.Helper()
		cmd := newBootstrapCommand(func(_ context.Context, name string) (bootstrapResult, error) {
			return bootstrapResult{ProjectID: "project-1", ProjectName: name, APIToken: "test-token"}, nil
		})
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetArgs(append([]string{"--name", name}, flags...))
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}

	t.Run("default", func(t *testing.T) {
		want := "Project created: " + name + " (project-1)\n\n" +
			"API Token (save this now — it will not be shown again):\ntest-token\n"
		if got := string(run(t)); got != want {
			t.Fatalf("output = %q, want %q", got, want)
		}
	})

	t.Run("json", func(t *testing.T) {
		var got map[string]string
		if err := json.Unmarshal(run(t, "--json"), &got); err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"project_id": "project-1", "project_name": name, "api_token": "test-token"}
		if !maps.Equal(got, want) {
			t.Fatalf("JSON = %v, want %v", got, want)
		}
	})
}

// TestBootstrapCommand_RequiresName exercises the command's flag
// wiring without a database: --name is required, so invoking bootstrap
// without it must fail before ever attempting to connect.
func TestBootstrapCommand_RequiresName(t *testing.T) {
	root := NewRootCommand()

	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"bootstrap"})

	err := root.Execute()
	if err == nil {
		t.Fatal("Execute() with no --name = nil error, want error")
	}
	if !strings.Contains(err.Error(), "name") {
		t.Fatalf("error = %q, want it to mention the missing --name flag", err.Error())
	}
}
