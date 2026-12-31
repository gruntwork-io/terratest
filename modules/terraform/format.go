package terraform

import (
	"fmt"
	"slices"

	"github.com/gruntwork-io/terratest/modules/core/v2/formatting"
)

// TerraformCommandsWithLockSupport is a list of all the Terraform commands that
// can obtain locks on Terraform state
var TerraformCommandsWithLockSupport = []string{
	"plan",
	"apply",
	"destroy",
	"init",
	"refresh",
	"taint",
	"untaint",
	"import",
}

// TerraformCommandsWithPlanFileSupport is a list of all the Terraform commands that support interacting with plan
// files.
var TerraformCommandsWithPlanFileSupport = []string{
	"plan",
	"apply",
	"show",
	"graph",
}

// FormatArgs converts the inputs to a format palatable to terraform. This includes converting the given vars to the
// format the Terraform CLI expects (-var key=value).
func FormatArgs(options *Options, args ...string) []string {
	var terraformArgs []string

	commandType := args[0]
	lockSupported := slices.Contains(TerraformCommandsWithLockSupport, commandType)
	planFileSupported := slices.Contains(TerraformCommandsWithPlanFileSupport, commandType)

	// Include -var and -var-file flags unless we're running 'apply' with a plan file
	includeVars := commandType != "apply" || options.PlanFilePath == ""

	terraformArgs = append(terraformArgs, args...)

	if includeVars {
		for _, v := range options.MixedVars {
			terraformArgs = append(terraformArgs, v.Args()...)
		}

		if options.SetVarsAfterVarFiles {
			terraformArgs = append(terraformArgs, FormatTerraformArgs("-var-file", options.VarFiles)...)
			terraformArgs = append(terraformArgs, FormatTerraformVarsAsArgs(options.Vars)...)
		} else {
			terraformArgs = append(terraformArgs, FormatTerraformVarsAsArgs(options.Vars)...)
			terraformArgs = append(terraformArgs, FormatTerraformArgs("-var-file", options.VarFiles)...)
		}
	}

	terraformArgs = append(terraformArgs, FormatTerraformArgs("-target", options.Targets)...)

	if options.NoColor {
		terraformArgs = append(terraformArgs, "-no-color")
	}

	if lockSupported {
		// If command supports locking, handle lock arguments
		terraformArgs = append(terraformArgs, FormatTerraformLockAsArgs(options.Lock, options.LockTimeout)...)
	}

	if planFileSupported {
		// The plan file arg should be last in the terraformArgs slice. Some commands use it as an input (e.g. show, apply)
		terraformArgs = append(terraformArgs, FormatTerraformPlanFileAsArg(commandType, options.PlanFilePath)...)
	}

	return terraformArgs
}

// FormatTerraformPlanFileAsArg formats the out variable as a command-line arg for Terraform (e.g. of the format
// -out=/some/path/to/plan.out or /some/path/to/plan.out). Only plan supports passing in the plan file as -out; the
// other commands expect it as the first positional argument. This returns an empty string if outPath is empty string.
func FormatTerraformPlanFileAsArg(commandType string, outPath string) []string {
	if outPath == "" {
		return nil
	}

	if commandType == "plan" {
		return []string{fmt.Sprintf("%s=%s", "-out", outPath)}
	}

	return []string{outPath}
}

// FormatTerraformVarsAsArgs formats the given variables as command-line args for Terraform (e.g. of the format
// -var key=value).
func FormatTerraformVarsAsArgs(vars map[string]any) []string {
	return formatTerraformArgs(vars, "-var", true, false)
}

// FormatTerraformLockAsArgs formats the lock and lock-timeout variables
// -lock, -lock-timeout
func FormatTerraformLockAsArgs(lockCheck bool, lockTimeout string) []string {
	lockArgs := []string{fmt.Sprintf("-lock=%v", lockCheck)}
	if lockTimeout != "" {
		lockTimeoutValue := fmt.Sprintf("%s=%s", "-lock-timeout", lockTimeout)
		lockArgs = append(lockArgs, lockTimeoutValue)
	}

	return lockArgs
}

// FormatTerraformPluginDirAsArgs formats the plugin-dir variable
// -plugin-dir
func FormatTerraformPluginDirAsArgs(pluginDir string) []string {
	return formatting.FormatPluginDirAsArgs(pluginDir)
}

// FormatTerraformArgs will format multiple args with the arg name (e.g. "-var-file", []string{"foo.tfvars", "bar.tfvars", "baz.tfvars.json"})
// returns "-var-file foo.tfvars -var-file bar.tfvars -var-file baz.tfvars.json"
func FormatTerraformArgs(argName string, args []string) []string {
	argsList := make([]string, 0, 2*len(args)) //nolint:mnd // each arg produces a name-value pair

	for _, argValue := range args {
		argsList = append(argsList, argName, argValue)
	}

	return argsList
}

// FormatTerraformBackendConfigAsArgs formats the given variables as backend config args for Terraform (e.g. of the
// format -backend-config=key=value).
func FormatTerraformBackendConfigAsArgs(vars map[string]any) []string {
	return formatting.FormatBackendConfigAsArgs(vars)
}

// Format the given vars into 'Terraform' format, with each var being prefixed with the given prefix. If
// useSpaceAsSeparator is true, a space will separate the prefix and each var (e.g., -var foo=bar). If
// useSpaceAsSeparator is false, an equals will separate the prefix and each var (e.g., -backend-config=foo=bar). If
// omitNil is false, then nil values will be included, (e.g. -backend-config=foo=null). If
// omitNil is true, then nil values will not be included, (e.g. -backend-config=foo). If
func formatTerraformArgs(vars map[string]any, prefix string, useSpaceAsSeparator bool, omitNil bool) []string {
	var args []string

	for key, value := range vars {
		var argValue string
		if omitNil && value == nil {
			argValue = key
		} else {
			hclString := formatting.ToHCLString(value, false)
			argValue = fmt.Sprintf("%s=%s", key, hclString)
		}

		if useSpaceAsSeparator {
			args = append(args, prefix, argValue)
		} else {
			args = append(args, fmt.Sprintf("%s=%s", prefix, argValue))
		}
	}

	return args
}
