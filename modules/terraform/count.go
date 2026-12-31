package terraform

import (
	"errors"
	"regexp"
	"strconv"

	"github.com/gruntwork-io/terratest/modules/core/v2/testing"
	"github.com/stretchr/testify/require"
)

// ResourceCount represents counts of resources affected by terraform apply/plan/destroy command.
// Imported and forgotten resources are not counted, so all counts are zero for a plan that only imports or forgets.
type ResourceCount struct {
	Add     int
	Change  int
	Destroy int
}

// Regular expressions for terraform commands stdout pattern matching.
const (
	applyRegexp             = `Apply complete! Resources: (?:\d+ imported, )?(\d+) added, (\d+) changed, (\d+) destroyed(?:, \d+ forgotten)?\.`
	destroyRegexp           = `Destroy complete! Resources: (\d+) destroyed\.`
	planWithChangesRegexp   = `(\033\[1m)?Plan:(\033\[0m)? (?:\033\[0m)?(?:\d+ to import, )?(\d+) to add, (\d+) to change, (\d+) to destroy`
	planWithNoChangesRegexp = `No changes\. (Infrastructure is up-to-date)|(Your infrastructure matches the configuration)\.`

	// '.' doesn't match newline by default in go. We must instruct the regex to match it with the 's' flag.
	planWithNoInfraChangesRegexp = `(?s)You can apply this plan.+without changing any real infrastructure`
)

// GetResourceCountErrMessage is the error message returned when terraform output cannot be parsed.
const GetResourceCountErrMessage = "can't parse Terraform output"

// GetResourceCount parses stdout/stderr of apply/plan/destroy commands and returns number of affected resources.
// This will fail the test if given stdout/stderr isn't a valid output of apply/plan/destroy.
func GetResourceCount(t testing.TestingT, cmdout string) *ResourceCount {
	cnt, err := GetResourceCountE(t, cmdout)
	require.NoError(t, err)

	return cnt
}

// GetResourceCountE parses stdout/stderr of apply/plan/destroy commands and returns number of affected resources.
func GetResourceCountE(t testing.TestingT, cmdout string) (*ResourceCount, error) {
	cnt := ResourceCount{}

	terraformCommandPatterns := []struct {
		regexpStr       string
		addPosition     int
		changePosition  int
		destroyPosition int
	}{
		{applyRegexp, 1, 2, 3},
		{destroyRegexp, -1, -1, 1},
		{planWithChangesRegexp, 3, 4, 5},
		{planWithNoChangesRegexp, -1, -1, -1},
		{planWithNoInfraChangesRegexp, -1, -1, -1},
	}

	for _, tc := range terraformCommandPatterns {
		pattern, err := regexp.Compile(tc.regexpStr)
		if err != nil {
			return nil, err
		}

		matches := pattern.FindStringSubmatch(cmdout)
		if matches != nil {
			if tc.addPosition != -1 {
				cnt.Add, err = strconv.Atoi(matches[tc.addPosition])
				if err != nil {
					return nil, err
				}
			}

			if tc.changePosition != -1 {
				cnt.Change, err = strconv.Atoi(matches[tc.changePosition])
				if err != nil {
					return nil, err
				}
			}

			if tc.destroyPosition != -1 {
				cnt.Destroy, err = strconv.Atoi(matches[tc.destroyPosition])
				if err != nil {
					return nil, err
				}
			}

			return &cnt, nil
		}
	}

	return nil, errors.New(GetResourceCountErrMessage)
}
