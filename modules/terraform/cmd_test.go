package terraform_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/core/v2/files"
	"github.com/gruntwork-io/terratest/modules/terraform/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTerraformCommand(t *testing.T) {
	t.Parallel()

	t.Run("Error", func(t *testing.T) {
		t.Parallel()

		testFolder, err := files.CopyTerraformFolderToTemp("../../test/fixtures/terraform-with-error", strings.ReplaceAll(t.Name(), "/", "-"))
		require.NoError(t, err)

		options := &terraform.Options{
			TerraformDir: testFolder,
		}
		terraform.InitContext(t, context.Background(), options)

		stdout, stderr, code, err := terraform.RunTerraformCommandAndGetStdOutErrCodeContextE(t, context.Background(), options, "apply", "-input=false", "-auto-approve")
		require.Error(t, err)
		assert.Contains(t, stdout, "Creating...", "should capture stdout")
		assert.Contains(t, stderr, "Error: ", "should capture stderr")
		assert.Positive(t, code)
	})

	t.Run("WithWarning", func(t *testing.T) {
		t.Parallel()

		testFolder, err := files.CopyTerraformFolderToTemp("../../test/fixtures/terraform-with-warning", strings.ReplaceAll(t.Name(), "/", "-"))
		require.NoError(t, err)

		options := &terraform.Options{
			TerraformDir: testFolder,
			WarningsAsErrors: map[string]string{
				".*lorem ipsum.*": "this warning message should shown.",
			},
		}
		terraform.InitContext(t, context.Background(), options)

		stdout, stderr, code, err := terraform.RunTerraformCommandAndGetStdOutErrCodeContextE(t, context.Background(), options, "apply", "-input=false", "-auto-approve")
		require.Error(t, err)
		assert.Contains(t, stdout, "Creating...", "should capture stdout")
		assert.Contains(t, stderr, "", "should capture stderr")
		assert.Positive(t, code)
	})

	t.Run("NoError", func(t *testing.T) {
		t.Parallel()

		testFolder, err := files.CopyTerraformFolderToTemp("../../test/fixtures/terraform-no-error", strings.ReplaceAll(t.Name(), "/", "-"))
		require.NoError(t, err)

		options := &terraform.Options{
			TerraformDir: testFolder,
		}

		{
			stdout, stderr, code := terraform.RunTerraformCommandAndGetStdOutErrCodeContext(t, context.Background(), options, "apply", "-input=false", "-auto-approve")
			assert.Contains(t, stdout, `test = "Hello, World"`, "should capture stdout")
			assert.Equal(t, 0, code)
			assert.Empty(t, stderr)
		}

		{
			stdout := terraform.RunTerraformCommandAndGetStdoutContext(t, context.Background(), options, "apply", "-input=false", "-auto-approve")
			assert.Contains(t, stdout, `test = "Hello, World"`, "should capture stdout")
		}
	})
}

func TestTerraformCommandExitCodeOfLastAttempt(t *testing.T) {
	t.Parallel()

	// The first attempt exits with 42, a signal ends the second one.
	folder := t.TempDir()
	binary := filepath.Join(folder, "fake-terraform.sh")
	script := "#!/usr/bin/env bash\nif [ -f attempted ]; then kill -9 $$; fi\ntouch attempted\necho 'try again' >&2\nexit 42\n"
	require.NoError(t, os.WriteFile(binary, []byte(script), 0o755))

	options := &terraform.Options{
		TerraformBinary:          binary,
		TerraformDir:             folder,
		RetryableTerraformErrors: map[string]string{"try again": "retry"},
		MaxRetries:               1,
	}

	_, _, code, err := terraform.RunTerraformCommandAndGetStdOutErrCodeContextE(t, context.Background(), options, "apply")
	require.ErrorContains(t, err, "signal: killed")
	assert.Equal(t, terraform.DefaultErrorExitCode, code)
}

func TestTerraformCommandExitCodeWithoutAttempt(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	options := &terraform.Options{TerraformBinary: "terraform-that-does-not-run", TerraformDir: t.TempDir()}

	_, _, code, err := terraform.RunTerraformCommandAndGetStdOutErrCodeContextE(t, ctx, options, "apply")
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, terraform.DefaultErrorExitCode, code)
}
