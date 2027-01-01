package formatting_test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/core/v2/formatting"
	"github.com/stretchr/testify/assert"
)

func TestFormatBackendConfigAsArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  map[string]any
		expect []string
	}{
		{
			name:   "empty config",
			input:  map[string]any{},
			expect: []string{},
		},
		{
			name:   "string value",
			input:  map[string]any{"bucket": "my-bucket"},
			expect: []string{"-backend-config=bucket=my-bucket"},
		},
		{
			name:   "nil value omitted",
			input:  map[string]any{"key": nil},
			expect: []string{"-backend-config=key"},
		},
		{
			name:   "multiple values",
			input:  map[string]any{"region": "us-east-1", "bucket": "state"},
			expect: []string{"-backend-config=bucket=state", "-backend-config=region=us-east-1"},
		},
		{
			name:   "nested string with quotes",
			input:  map[string]any{"assume_role": map[string]string{"policy": `{"a":"b"}`}},
			expect: []string{`-backend-config=assume_role={"policy" = "{\"a\":\"b\"}"}`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := formatting.FormatBackendConfigAsArgs(tt.input)
			assert.ElementsMatch(t, tt.expect, result)
		})
	}
}

func TestFormatPluginDirAsArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  string
		expect []string
	}{
		{
			name:   "empty path",
			input:  "",
			expect: nil,
		},
		{
			name:   "valid path",
			input:  "/path/to/plugins",
			expect: []string{"-plugin-dir=/path/to/plugins"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := formatting.FormatPluginDirAsArgs(tt.input)
			assert.Equal(t, tt.expect, result)
		})
	}
}

func TestToHclString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  any
		expect string
	}{
		{"nil", nil, "null"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"string", "hello", "hello"},
		{"int", 42, "42"},
		{"list of strings", []string{"a", "b"}, `["a", "b"]`},
		{"list of ints", []int{1, 2, 3}, "[1, 2, 3]"},
		{"map", map[string]string{"key": "value"}, `{"key" = "value"}`},
		{"nested list", []any{[]int{1, 2}}, "[[1, 2]]"},
		{"top-level string is not escaped", `{"a":"b"}`, `{"a":"b"}`},
		{"quotes in list", []string{`{"a":"b"}`}, `["{\"a\":\"b\"}"]`},
		{"backslash in list", []string{`C:\temp`}, `["C:\\temp"]`},
		{"control characters in list", []string{"a\nb\rc\td"}, `["a\nb\rc\td"]`},
		{"template sequences in list", []string{"${a} %{b} $5 100%"}, `["$${a} %%{b} $5 100%"]`},
		{"quotes in map", map[string]string{`"k"`: `"v"`}, `{"\"k\"" = "\"v\""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := formatting.ToHCLString(tt.input, false)
			assert.Equal(t, tt.expect, result)
		})
	}
}

func TestToHclStringNested(t *testing.T) {
	t.Parallel()

	// Nested strings should be quoted
	result := formatting.ToHCLString("nested", true)
	assert.Equal(t, `"nested"`, result)

	// Non-nested strings should not be quoted
	result = formatting.ToHCLString("not-nested", false)
	assert.Equal(t, "not-nested", result)
}
