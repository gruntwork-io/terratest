package terragrunt

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
)

// RemoveLogLines removes terragrunt log lines and metadata from output.
func RemoveLogLines(rawOutput string) string {
	lines := strings.Split(rawOutput, "\n")

	var result []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip empty lines, terragrunt log lines, and metadata lines
		if trimmed == "" {
			continue
		}

		if IsLogLine(trimmed) || IsMetadataLine(trimmed) {
			continue
		}

		result = append(result, trimmed)
	}

	return strings.Join(result, "\n")
}

// IsMetadataLine checks if a line is terragrunt metadata (e.g., "Group 1", "- Unit ./foo").
func IsMetadataLine(line string) bool {
	return tgMetadataPattern.MatchString(line)
}

// newLogLinePattern matches the new terragrunt log format: "HH:MM:SS.mmm LEVEL ..."
// Example: "20:41:53.564 INFO   Generating unit father..."
var newLogLinePattern = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}\.\d{3}\s+(INFO|WARN|ERROR|DEBUG|TRACE|STDOUT|STDERR)\s+`)

// tgMetadataPattern matches terragrunt metadata lines like "Group 1" or "- Unit ./foo"
var tgMetadataPattern = regexp.MustCompile(`^(Group \d+|- Unit )`)

// IsLogLine checks if a line is a terragrunt log line.
func IsLogLine(line string) bool {
	// Old format: time=... level=... msg=...
	if strings.HasPrefix(line, "time=") && strings.Contains(line, "level=") && strings.Contains(line, "msg=") {
		return true
	}
	// New format (terragrunt 0.88+): HH:MM:SS.mmm LEVEL message
	return newLogLinePattern.MatchString(line)
}

// ExtractJSONContent extracts only JSON objects from terragrunt output,
// filtering out log lines and other non-JSON content like "Group 1" or "- Unit ./foo".
// Uses json.Decoder to correctly handle braces inside JSON string values.
func ExtractJSONContent(rawOutput string) (string, error) {
	lines := strings.Split(rawOutput, "\n")

	var filtered []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || IsLogLine(trimmed) || IsMetadataLine(trimmed) {
			continue
		}

		filtered = append(filtered, trimmed)
	}

	remaining := strings.Join(filtered, "\n")
	if remaining == "" {
		return "", nil
	}

	dec := json.NewDecoder(strings.NewReader(remaining))

	var results []string

	for dec.More() {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return "", err
		}

		results = append(results, string(raw))
	}

	return strings.Join(results, "\n"), nil
}

// CleanTerragruntOutput extracts the actual output value from terragrunt stack's verbose output.
//
// Example input (raw tg output):
//
//	time=2023-07-11T10:30:45Z level=info prefix=foo tf-path=terraform msg=Initializing...
//	time=2023-07-11T10:30:46Z level=info prefix=foo tf-path=terraform msg=Running command...
//	"my-bucket-name"
//
// Example output (cleaned):
//
//	my-bucket-name
//
// For JSON values, it preserves the structure:
// Input:
//
//	time=2023-07-11T10:30:45Z level=info prefix=foo tf-path=terraform msg=Running...
//	{"vpc_id": "vpc-12345", "subnet_ids": ["subnet-1", "subnet-2"]}
//
// Output:
//
//	{"vpc_id": "vpc-12345", "subnet_ids": ["subnet-1", "subnet-2"]}
func CleanTerragruntOutput(rawOutput string) string {
	// Remove terragrunt log lines and metadata
	finalOutput := RemoveLogLines(rawOutput)
	if finalOutput == "" {
		return ""
	}

	// Check if it's JSON (starts with { or [)
	if strings.HasPrefix(finalOutput, "{") || strings.HasPrefix(finalOutput, "[") {
		// For JSON output, return as-is
		return finalOutput
	}

	// For simple values, remove surrounding quotes if present
	// Use TrimPrefix/TrimSuffix to remove exactly one quote from each end
	if strings.HasPrefix(finalOutput, "\"") && strings.HasSuffix(finalOutput, "\"") {
		finalOutput = strings.TrimPrefix(finalOutput, "\"")
		finalOutput = strings.TrimSuffix(finalOutput, "\"")
	}

	return finalOutput
}

// CleanTerragruntJSON cleans the JSON output from a terragrunt stack command that
// returns a single combined JSON object. Returns an error if the output contains
// multiple JSON objects (use [ExtractJSONContent] directly for multi-object output).
//
// Example input (raw tg JSON output):
//
//	time=2023-07-11T10:30:45Z level=info prefix=mother tf-path=terraform msg=Initializing...
//	time=2023-07-11T10:30:46Z level=info prefix=mother tf-path=terraform msg=Running command...
//	{"mother":{"output":"./test.txt"},"father":{"output":"./test.txt"}}
//
// Example output (cleaned and formatted):
//
//	{
//	  "mother": {
//	    "output": "./test.txt"
//	  },
//	  "father": {
//	    "output": "./test.txt"
//	  }
//	}
func CleanTerragruntJSON(input string) (string, error) {
	// Extract only JSON content, filtering out log lines and other non-JSON content
	cleaned, err := ExtractJSONContent(input)
	if err != nil {
		return "", err
	}

	// Parse JSON. UseNumber keeps numeric literals exact instead of rounding them through float64.
	var jsonObj any

	decoder := json.NewDecoder(strings.NewReader(cleaned))
	decoder.UseNumber()

	if err := decoder.Decode(&jsonObj); err != nil {
		return "", err
	}

	// Reject trailing data after the first JSON value, as json.Unmarshal does.
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return "", errors.New("unexpected data after top-level JSON value")
	}

	// Format JSON output with indentation
	normalized, err := json.MarshalIndent(jsonObj, "", "  ")
	if err != nil {
		return "", err
	}

	return string(normalized), nil
}
