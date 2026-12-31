package terraform_test

import (
	"context"
	"testing"

	"github.com/gruntwork-io/terratest/modules/core/v2/files"
	ttesting "github.com/gruntwork-io/terratest/modules/core/v2/testing"
	"github.com/gruntwork-io/terratest/modules/terraform/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetResourceCount(t *testing.T) {
	t.Parallel()
	testFolder, err := files.CopyTerraformFolderToTemp("../../test/fixtures/terraform-basic-configuration", t.Name())
	require.NoError(t, err)

	terraformOptions := &terraform.Options{
		TerraformDir: testFolder,
		Vars: map[string]any{
			"cnt": 1,
		},
	}

	cnt := terraform.GetResourceCount(t, terraform.InitAndPlanContext(t, context.Background(), terraformOptions))
	assert.Equal(t, 1, cnt.Add)
	assert.Equal(t, 0, cnt.Change)
	assert.Equal(t, 0, cnt.Destroy)
}

func TestGetResourceCountEColor(t *testing.T) { //nolint:tparallel // subtests share mutable terraform options
	t.Parallel()

	runTestGetResourceCountE(t, false)
}

func TestGetResourceCountENoColor(t *testing.T) { //nolint:tparallel // subtests share mutable terraform options
	t.Parallel()

	runTestGetResourceCountE(t, true)
}

func TestGetResourceCountEOutputFormats(t *testing.T) {
	t.Parallel()

	expected := &terraform.ResourceCount{Add: 1, Change: 2, Destroy: 3}

	testCases := []struct {
		name   string
		output string
	}{
		{name: "Plan", output: "\nPlan: 1 to add, 2 to change, 3 to destroy.\n"},
		{name: "PlanColor", output: "\n\033[1mPlan:\033[0m 1 to add, 2 to change, 3 to destroy.\n\033[0m"},
		// Terraform 1.14 and later reset the color again before the counts
		{name: "PlanColorTwoResets", output: "\n\033[1mPlan:\033[0m \033[0m1 to add, 2 to change, 3 to destroy.\n"},
		{name: "PlanActions", output: "\nPlan: 1 to add, 2 to change, 3 to destroy. Actions: 4 to invoke.\n"},
		{name: "PlanImport", output: "\nPlan: 4 to import, 1 to add, 2 to change, 3 to destroy.\n"},
		{name: "PlanImportColor", output: "\n\033[1mPlan:\033[0m 4 to import, 1 to add, 2 to change, 3 to destroy.\n\033[0m"},
		{
			name:   "PlanImportColorTwoResets",
			output: "\n\033[1mPlan:\033[0m \033[0m4 to import, 1 to add, 2 to change, 3 to destroy.\n",
		},
		{name: "PlanForget", output: "\nPlan: 1 to add, 2 to change, 3 to destroy, 4 to forget.\n"},
		{name: "Apply", output: "\nApply complete! Resources: 1 added, 2 changed, 3 destroyed.\n"},
		{name: "ApplyImport", output: "\nApply complete! Resources: 4 imported, 1 added, 2 changed, 3 destroyed.\n"},
		{name: "ApplyForget", output: "\nApply complete! Resources: 1 added, 2 changed, 3 destroyed, 4 forgotten.\n"},
		{
			name:   "ApplyImportForget",
			output: "\nApply complete! Resources: 4 imported, 1 added, 2 changed, 3 destroyed, 5 forgotten.\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cnt, err := terraform.GetResourceCountE(t, tc.output)
			require.NoError(t, err)
			assert.Equal(t, expected, cnt)
		})
	}
}

func runTestGetResourceCountE(t *testing.T, noColor bool) { //nolint:tparallel // subtests share mutable terraform options
	t.Helper()
	testCases := []struct {
		tfFuncToRun     func(t ttesting.TestingT, ctx context.Context, options *terraform.Options) string
		name            string
		cntValue        int
		expectedAdd     int
		expectedChange  int
		expectedDestroy int
	}{
		{name: "PlanZero", tfFuncToRun: terraform.InitAndPlanContext, cntValue: 0, expectedAdd: 0, expectedChange: 0, expectedDestroy: 0},
		{name: "ApplyZero", tfFuncToRun: terraform.InitAndApplyContext, cntValue: 0, expectedAdd: 0, expectedChange: 0, expectedDestroy: 0},
		{name: "PlanAddResouce", tfFuncToRun: terraform.InitAndPlanContext, cntValue: 2, expectedAdd: 2, expectedChange: 0, expectedDestroy: 0},
		{name: "ApplyAddResouce", tfFuncToRun: terraform.InitAndApplyContext, cntValue: 2, expectedAdd: 2, expectedChange: 0, expectedDestroy: 0},
		{name: "PlanNoOp", tfFuncToRun: terraform.InitAndApplyContext, cntValue: 2, expectedAdd: 0, expectedChange: 0, expectedDestroy: 0},
		{name: "ApplyNoOp", tfFuncToRun: terraform.InitAndApplyContext, cntValue: 2, expectedAdd: 0, expectedChange: 0, expectedDestroy: 0},
		{name: "PlanDestroyResource", tfFuncToRun: terraform.InitAndPlanContext, cntValue: 1, expectedAdd: 0, expectedChange: 0, expectedDestroy: 1},
		{name: "ApplyDestroyResource", tfFuncToRun: terraform.InitAndApplyContext, cntValue: 1, expectedAdd: 0, expectedChange: 0, expectedDestroy: 1},
		{name: "Destroy", tfFuncToRun: terraform.DestroyContext, cntValue: 1, expectedAdd: 0, expectedChange: 0, expectedDestroy: 1},
		{name: "DestroyNoOp", tfFuncToRun: terraform.DestroyContext, cntValue: 1, expectedAdd: 0, expectedChange: 0, expectedDestroy: 0},
	}

	testFolder, err := files.CopyTerraformFolderToTemp("../../test/fixtures/terraform-basic-configuration", t.Name())
	require.NoError(t, err)

	terraformOptions := &terraform.Options{
		TerraformDir: testFolder,
		Vars: map[string]any{
			"cnt": 0,
		},
		NoColor: noColor,
	}

	for _, tc := range testCases {
		t.Run(tc.name,
			func(t *testing.T) {
				terraformOptions.Vars["cnt"] = tc.cntValue
				cnt, err := terraform.GetResourceCountE(t, tc.tfFuncToRun(t, context.Background(), terraformOptions))
				require.NoError(t, err)
				assert.Equal(t, tc.expectedAdd, cnt.Add)
				assert.Equal(t, tc.expectedChange, cnt.Change)
				assert.Equal(t, tc.expectedDestroy, cnt.Destroy)
			})
	}

	t.Run("InvalidInput",
		func(t *testing.T) {
			terraformOptions.Vars["cnt"] = "abc"
			cmdout, _ := terraform.PlanContextE(t, context.Background(), terraformOptions)
			cnt, err := terraform.GetResourceCountE(t, cmdout)
			require.EqualError(t, err, terraform.GetResourceCountErrMessage)
			assert.Nil(t, cnt)
		})
}
