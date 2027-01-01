package terraform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/gruntwork-io/terratest/modules/core/v2/testing"
	"github.com/stretchr/testify/require"
)

const skipJSONLogLine = " msg="

var (
	// ansiLineRegex matches lines starting with ANSI escape codes for text formatting (e.g., colors, styles).
	ansiLineRegex = regexp.MustCompile(`(?m)^\x1b\[[0-9;]*m.*`)
	// tgLogLevel matches log lines containing fields for time, level, prefix, binary, and message, each with non-whitespace values.
	tgLogLevel = regexp.MustCompile(`.*time=\S+ level=\S+ prefix=\S+ binary=\S+ msg=.*`)
)

// OutputContext calls terraform output for the given variable and returns its string value representation.
// It is only designed to work with primitive terraform types: string, number and bool.
// Please use OutputStructContext for anything else. The context argument can be used for cancellation or
// timeout control.
func OutputContext(t testing.TestingT, ctx context.Context, options *Options, key string) string {
	out, err := OutputContextE(t, ctx, options, key)
	require.NoError(t, err)

	return out
}

// OutputContextE calls terraform output for the given variable and returns its string value representation.
// It is only designed to work with primitive terraform types: string, number and bool.
// Please use OutputStructContextE for anything else. The context argument can be used for cancellation or
// timeout control.
func OutputContextE(t testing.TestingT, ctx context.Context, options *Options, key string) (string, error) {
	var val any

	out, err := OutputJSONContextE(t, ctx, options, key)
	if err == nil {
		err = unmarshalOutputValue(out, &val)
	}

	return fmt.Sprintf("%v", val), err
}

// OutputRequiredContext calls terraform output for the given variable and returns its value. If the value is empty,
// the test is failed. The context argument can be used for cancellation or timeout control.
func OutputRequiredContext(t testing.TestingT, ctx context.Context, options *Options, key string) string {
	out, err := OutputRequiredContextE(t, ctx, options, key)
	require.NoError(t, err)

	return out
}

// OutputRequiredContextE calls terraform output for the given variable and returns its value. If the value is empty,
// an error is returned. The context argument can be used for cancellation or timeout control.
func OutputRequiredContextE(t testing.TestingT, ctx context.Context, options *Options, key string) (string, error) {
	out, err := OutputContextE(t, ctx, options, key)
	if err != nil {
		return "", err
	}

	if out == "" {
		return "", EmptyOutput(key)
	}

	return out, nil
}

// parseMap takes a map of interfaces and parses the types.
// It is recursive which allows it to support complex nested structures.
// At this time, this function uses https://golang.org/pkg/strconv/#ParseInt
// to determine if a number should be a float or an int. For this reason, if you are
// expecting a float with a zero as the "tenth" you will need to manually convert
// the return value to a float.
//
// This function exists to map return values of the terraform outputs to intuitive
// types. ie, if you are expecting a value of "1" you are implicitly expecting an int.
//
// This also allows the work to be executed recursively to support complex data types.
func parseMap(m map[string]any) (map[string]any, error) {
	result := make(map[string]any)

	for k, v := range m {
		switch vt := v.(type) {
		case map[string]any:
			nestedMap, err := parseMap(vt)
			if err != nil {
				return nil, err
			}

			result[k] = nestedMap
		case []any:
			nestedList, err := parseList(vt)
			if err != nil {
				return nil, err
			}

			result[k] = nestedList
		case float64:
			result[k] = parseFloat(vt)
		default:
			result[k] = vt
		}
	}

	return result, nil
}

func parseList(items []any) (_ []any, err error) {
	for i, v := range items {
		rv := reflect.ValueOf(v)

		switch rv.Kind() {
		case reflect.Map:
			items[i], err = parseMap(rv.Interface().(map[string]any))
		case reflect.Slice, reflect.Array:
			items[i], err = parseList(rv.Interface().([]any))
		case reflect.Float64:
			items[i] = parseFloat(v)
		}

		if err != nil {
			return nil, err
		}
	}

	return items, nil
}

func parseFloat(v any) any {
	testInt, err := strconv.ParseInt((fmt.Sprintf("%v", v)), 10, 0)
	if err == nil {
		return int(testInt)
	}

	return v
}

// OutputMapOfObjectsContext calls terraform output for the given variable and returns its value as a map of
// lists/maps. If the output value is not a map of lists/maps, then it fails the test. The context argument
// can be used for cancellation or timeout control.
func OutputMapOfObjectsContext(t testing.TestingT, ctx context.Context, options *Options, key string) map[string]any {
	out, err := OutputMapOfObjectsContextE(t, ctx, options, key)
	require.NoError(t, err)

	return out
}

// OutputMapOfObjectsContextE calls terraform output for the given variable and returns its value as a map of
// lists/maps. Also returns an error object if an error was generated. If the output value is not a map of
// lists/maps, then it returns an error. The context argument can be used for cancellation or timeout control.
func OutputMapOfObjectsContextE(t testing.TestingT, ctx context.Context, options *Options, key string) (map[string]any, error) {
	out, err := OutputJSONContextE(t, ctx, options, key)
	if err != nil {
		return nil, err
	}

	var output map[string]any

	if err := json.Unmarshal([]byte(out), &output); err != nil {
		return nil, err
	}

	return parseMap(output)
}

// OutputListOfObjectsContext calls terraform output for the given variable and returns its value as a list of
// maps/lists. If the output value is not a list of maps/lists, then it fails the test. The context argument
// can be used for cancellation or timeout control.
func OutputListOfObjectsContext(t testing.TestingT, ctx context.Context, options *Options, key string) []map[string]any {
	out, err := OutputListOfObjectsContextE(t, ctx, options, key)
	require.NoError(t, err)

	return out
}

// OutputListOfObjectsContextE calls terraform output for the given variable and returns its value as a list of
// maps/lists. Also returns an error object if an error was generated. If the output value is not a list of
// maps/lists, then it returns an error. The context argument can be used for cancellation or timeout control.
func OutputListOfObjectsContextE(t testing.TestingT, ctx context.Context, options *Options, key string) ([]map[string]any, error) {
	out, err := OutputJSONContextE(t, ctx, options, key)
	if err != nil {
		return nil, err
	}

	var output []map[string]any

	if err := json.Unmarshal([]byte(out), &output); err != nil {
		return nil, err
	}

	var result []map[string]any

	for _, m := range output {
		newMap, err := parseMap(m)
		if err != nil {
			return nil, err
		}

		result = append(result, newMap)
	}

	return result, nil
}

// OutputListContext calls terraform output for the given variable and returns its value as a list.
// If the output value is not a list type, then it fails the test. The context argument can be used for
// cancellation or timeout control.
func OutputListContext(t testing.TestingT, ctx context.Context, options *Options, key string) []string {
	out, err := OutputListContextE(t, ctx, options, key)
	require.NoError(t, err)

	return out
}

// OutputListContextE calls terraform output for the given variable and returns its value as a list.
// If the output value is not a list type, then it returns an error. The context argument can be used for
// cancellation or timeout control.
func OutputListContextE(t testing.TestingT, ctx context.Context, options *Options, key string) ([]string, error) {
	out, err := OutputJSONContextE(t, ctx, options, key)
	if err != nil {
		return nil, err
	}

	var output any

	if err := unmarshalOutputValue(out, &output); err != nil {
		return nil, err
	}

	if outputList, isList := output.([]any); isList {
		return parseListOutputTerraform(outputList)
	}

	return nil, UnexpectedOutputType{Key: key, ExpectedType: "map or list", ActualType: reflect.TypeOf(output).String()}
}

// parseListOutputTerraform parses a list output in the format returned by Terraform 0.12 and newer versions.
func parseListOutputTerraform(outputList []any) ([]string, error) {
	list := make([]string, 0, len(outputList))

	for _, item := range outputList {
		list = append(list, fmt.Sprintf("%v", item))
	}

	return list, nil
}

// OutputMapContext calls terraform output for the given variable and returns its value as a map.
// If the output value is not a map type, then it fails the test. The context argument can be used for
// cancellation or timeout control.
func OutputMapContext(t testing.TestingT, ctx context.Context, options *Options, key string) map[string]string {
	out, err := OutputMapContextE(t, ctx, options, key)
	require.NoError(t, err)

	return out
}

// OutputMapContextE calls terraform output for the given variable and returns its value as a map.
// If the output value is not a map type, then it returns an error. The context argument can be used for
// cancellation or timeout control.
func OutputMapContextE(t testing.TestingT, ctx context.Context, options *Options, key string) (map[string]string, error) {
	out, err := OutputJSONContextE(t, ctx, options, key)
	if err != nil {
		return nil, err
	}

	outputMap := map[string]any{}

	if err := unmarshalOutputValue(out, &outputMap); err != nil {
		return nil, err
	}

	return stringifyOutputMap(outputMap), nil
}

func stringifyOutputMap(outputMap map[string]any) map[string]string {
	resultMap := make(map[string]string, len(outputMap))

	for k, v := range outputMap {
		resultMap[k] = fmt.Sprintf("%v", v)
	}

	return resultMap
}

// OutputForKeysContext calls terraform output for the given key list and returns values as a map.
// If keys are not found in the output, it fails the test. The context argument can be used for
// cancellation or timeout control.
func OutputForKeysContext(t testing.TestingT, ctx context.Context, options *Options, keys []string) map[string]any {
	out, err := OutputForKeysContextE(t, ctx, options, keys)
	require.NoError(t, err)

	return out
}

// OutputForKeysContextE calls terraform output for the given key list and returns values as a map.
// The returned values are of type any and need to be type casted as necessary. The context
// argument can be used for cancellation or timeout control.
func OutputForKeysContextE(t testing.TestingT, ctx context.Context, options *Options, keys []string) (map[string]any, error) {
	out, err := OutputJSONContextE(t, ctx, options, "")
	if err != nil {
		return nil, err
	}

	outputMap := map[string]map[string]any{}

	if err := json.Unmarshal([]byte(out), &outputMap); err != nil {
		return nil, err
	}

	if keys == nil {
		outputKeys := make([]string, 0, len(outputMap))

		for k := range outputMap {
			outputKeys = append(outputKeys, k)
		}

		keys = outputKeys
	}

	resultMap := make(map[string]any)

	for _, key := range keys {
		value, containsValue := outputMap[key]["value"]
		if !containsValue {
			return nil, OutputKeyNotFound(key)
		}

		resultMap[key] = value
	}

	return resultMap, nil
}

// OutputJSONContext calls terraform output for the given variable and returns the result as a JSON string.
// If key is an empty string, it will return all the output variables. The context argument can be used for
// cancellation or timeout control.
func OutputJSONContext(t testing.TestingT, ctx context.Context, options *Options, key string) string {
	str, err := OutputJSONContextE(t, ctx, options, key)
	require.NoError(t, err)

	return str
}

// OutputJSONContextE calls terraform output for the given variable and returns the result as a JSON string.
// If key is an empty string, it will return all the output variables. The context argument can be used for
// cancellation or timeout control.
func OutputJSONContextE(t testing.TestingT, ctx context.Context, options *Options, key string) (string, error) {
	args := []string{"output", "-no-color", "-json"}

	args = append(args, options.ExtraArgs.Output...)

	if key != "" {
		args = append(args, key)
	}

	rawJSON, err := RunTerraformCommandAndGetStdoutContextE(t, ctx, options, args...)
	if err != nil {
		return rawJSON, err
	}

	return cleanJSON(rawJSON)
}

// OutputStructContext calls terraform output for the given variable and stores the result in the value
// pointed to by v. If v is nil or not a pointer, or if the value returned by Terraform is not appropriate
// for a given target type, it fails the test. The context argument can be used for cancellation or timeout
// control.
func OutputStructContext(t testing.TestingT, ctx context.Context, options *Options, key string, v any) {
	err := OutputStructContextE(t, ctx, options, key, v)
	require.NoError(t, err)
}

// OutputStructContextE calls terraform output for the given variable and stores the result in the value
// pointed to by v. If v is nil or not a pointer, or if the value returned by Terraform is not appropriate
// for a given target type, it returns an error. The context argument can be used for cancellation or timeout
// control.
func OutputStructContextE(t testing.TestingT, ctx context.Context, options *Options, key string, v any) error {
	out, err := OutputJSONContextE(t, ctx, options, key)
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(out), &v)
}

// OutputAllContext calls terraform output and returns all values as a map.
// If there is an error fetching the output, it fails the test. The context argument can be used for
// cancellation or timeout control.
func OutputAllContext(t testing.TestingT, ctx context.Context, options *Options) map[string]any {
	out, err := OutputAllContextE(t, ctx, options)
	require.NoError(t, err)

	return out
}

// OutputAllContextE calls terraform output and returns all the outputs as a map. The context argument can
// be used for cancellation or timeout control.
func OutputAllContextE(t testing.TestingT, ctx context.Context, options *Options) (map[string]any, error) {
	return OutputForKeysContextE(t, ctx, options, nil)
}

// unmarshalUseNumber is json.Unmarshal, except that numbers decoded into an any are json.Number, so they keep
// their exact literal (9007199254740993) instead of a rounded float64.
func unmarshalUseNumber(data string, v any) error {
	decoder := json.NewDecoder(strings.NewReader(data))
	decoder.UseNumber()

	if err := decoder.Decode(v); err != nil {
		return err
	}

	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after top-level JSON value")
	}

	return nil
}

// unmarshalOutputValue decodes a Terraform output for the string-returning helpers. Integer literals stay exact
// (1000000, 9007199254740993); any other number is formatted as a float64, as before, so computed decimals such
// as 1/3 do not come back with every digit Terraform printed.
func unmarshalOutputValue(data string, v any) error {
	if err := unmarshalUseNumber(data, v); err != nil {
		return err
	}

	switch p := v.(type) {
	case *any:
		*p = floatifyDecimals(*p)
	case *map[string]any:
		*p = floatifyDecimals(*p).(map[string]any)
	}

	return nil
}

func floatifyDecimals(v any) any {
	switch x := v.(type) {
	case json.Number:
		if !strings.ContainsAny(x.String(), ".eE") {
			return x
		}

		if f, err := x.Float64(); err == nil {
			return f
		}

		return x
	case []any:
		for i := range x {
			x[i] = floatifyDecimals(x[i])
		}
	case map[string]any:
		for k := range x {
			x[k] = floatifyDecimals(x[k])
		}
	}

	return v
}

// cleanJSON removes ANSI characters from the JSON and normalizes formatting.
func cleanJSON(input string) (string, error) {

	cleaned := ansiLineRegex.ReplaceAllString(input, "")
	cleaned = tgLogLevel.ReplaceAllString(cleaned, "")

	lines := strings.Split(cleaned, "\n")

	var result []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed != "" && !strings.Contains(trimmed, skipJSONLogLine) {
			result = append(result, trimmed)
		}
	}

	ansiClean := strings.Join(result, "\n")

	var jsonObj any

	if err := unmarshalUseNumber(ansiClean, &jsonObj); err != nil {
		return "", err
	}

	normalized, err := json.MarshalIndent(jsonObj, "", "  ")
	if err != nil {
		return "", err
	}

	return string(normalized), nil
}
