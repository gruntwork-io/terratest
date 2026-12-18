package terraform

import (
	"context"
	"strings"

	"github.com/gruntwork-io/terratest/modules/core/v2/testing"
	"github.com/stretchr/testify/require"
)

// WorkspaceSelectOrNewContext runs terraform workspace with the given options and the workspace name
// and returns the name of the current workspace. It tries to select a workspace with the given
// name, or it creates a new one if it doesn't exist. The context argument can be used for
// cancellation or timeout control.
func WorkspaceSelectOrNewContext(t testing.TestingT, ctx context.Context, options *Options, name string) string {
	out, err := WorkspaceSelectOrNewContextE(t, ctx, options, name)
	if err != nil {
		t.Fatal(err)
	}

	return out
}

// WorkspaceSelectOrNewContextE runs terraform workspace with the given options and the workspace name
// and returns the name of the current workspace. It tries to select a workspace with the given
// name, or it creates a new one if it doesn't exist. The context argument can be used for
// cancellation or timeout control.
func WorkspaceSelectOrNewContextE(t testing.TestingT, ctx context.Context, options *Options, name string) (string, error) {
	out, err := RunTerraformCommandContextE(t, ctx, options, "workspace", "list")
	if err != nil {
		return "", err
	}

	if IsExistingWorkspace(out, name) {
		_, err = RunTerraformCommandContextE(t, ctx, options, prepend(options.ExtraArgs.WorkspaceSelect, "workspace", "select", name)...)
	} else {
		_, err = RunTerraformCommandContextE(t, ctx, options, prepend(options.ExtraArgs.WorkspaceNew, "workspace", "new", name)...)
	}

	if err != nil {
		return "", err
	}

	return RunTerraformCommandContextE(t, ctx, options, "workspace", "show")
}

// WorkspaceDeleteContext removes the specified terraform workspace with the given options.
// It returns the name of the current workspace AFTER deletion.
// If the workspace to delete is the current one, then it tries to switch to the "default" workspace.
// Deleting the workspace "default" is not supported and only returns an empty string (to avoid a fatal error).
// The context argument can be used for cancellation or timeout control.
func WorkspaceDeleteContext(t testing.TestingT, ctx context.Context, options *Options, name string) string {
	out, err := WorkspaceDeleteContextE(t, ctx, options, name)
	require.NoError(t, err)

	return out
}

// WorkspaceDeleteContextE removes the specified terraform workspace with the given options.
// It returns the name of the current workspace AFTER deletion, and the returned error (that can be nil).
// If the workspace to delete is the current one, then it tries to switch to the "default" workspace.
// Deleting the workspace "default" is not supported. The context argument can be used for cancellation
// or timeout control.
func WorkspaceDeleteContextE(t testing.TestingT, ctx context.Context, options *Options, name string) (string, error) {
	currentWorkspace, err := RunTerraformCommandContextE(t, ctx, options, "workspace", "show")
	if err != nil {
		return currentWorkspace, err
	}

	if name == "default" {
		return currentWorkspace, &UnsupportedDefaultWorkspaceDeletion{}
	}

	out, err := RunTerraformCommandContextE(t, ctx, options, "workspace", "list")
	if err != nil {
		return currentWorkspace, err
	}

	if !IsExistingWorkspace(out, name) {
		return currentWorkspace, WorkspaceDoesNotExist(name)
	}

	if currentWorkspace == name {
		currentWorkspace, err = WorkspaceSelectOrNewContextE(t, ctx, options, "default")
		if err != nil {
			return currentWorkspace, err
		}
	}

	_, err = RunTerraformCommandContextE(t, ctx, options, prepend(options.ExtraArgs.WorkspaceDelete, "workspace", "delete", name)...)

	return currentWorkspace, err
}

// IsExistingWorkspace checks if a workspace with the given name exists in the terraform workspace list output.
// Each line's last whitespace-separated field is compared with name, so both the current-workspace marker ("* ")
// and older Terragrunt log prefixes (e.g. "10:31:38.802 STDOUT tofu: * foo") are ignored while a longer name
// that only ends with name does not match.
func IsExistingWorkspace(out string, name string) bool {
	for _, ws := range strings.Split(out, "\n") {
		fields := strings.Fields(ws)
		if len(fields) > 0 && fields[len(fields)-1] == name {
			return true
		}
	}

	return false
}
