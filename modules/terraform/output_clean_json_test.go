package terraform

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCleanJSONPreservesLargeIntegers(t *testing.T) {
	t.Parallel()

	out, err := cleanJSON(`{"id":9007199254740993}`)
	require.NoError(t, err)

	var v struct {
		ID int64 `json:"id"`
	}

	require.NoError(t, json.Unmarshal([]byte(out), &v))
	assert.Equal(t, int64(9007199254740993), v.ID)
}

func TestCleanJSONRejectsTrailingGarbage(t *testing.T) {
	t.Parallel()

	_, err := cleanJSON(`{"a":1} garbage`)
	require.Error(t, err)
}

func TestCleanJSONNormalizesFormatting(t *testing.T) {
	t.Parallel()

	out, err := cleanJSON(`{"b":[1,2.5],"a":"x"}`)
	require.NoError(t, err)
	assert.Equal(t, "{\n  \"a\": \"x\",\n  \"b\": [\n    1,\n    2.5\n  ]\n}", out)
}

// thirdLiteral is what `terraform output -json` prints for `value = 1/3`.
const thirdLiteral = "0.3333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333333335"

func TestOutputStringFormattingKeepsLargeNumbers(t *testing.T) {
	t.Parallel()

	// Scalar (OutputContextE), list (OutputListContextE) and map (OutputMapContextE) outputs are
	// formatted with %v, which turns a float64 into 1e+06 or 9.007199254740992e+15.
	var scalar any

	require.NoError(t, unmarshalOutputValue(`1000000`, &scalar))
	assert.Equal(t, "1000000", fmt.Sprintf("%v", scalar))

	require.NoError(t, unmarshalOutputValue(`9007199254740993`, &scalar))
	assert.Equal(t, "9007199254740993", fmt.Sprintf("%v", scalar))

	// `terraform output -json` of `1/3` prints every digit; the string helpers keep returning the float64 form.
	require.NoError(t, unmarshalOutputValue(thirdLiteral, &scalar))
	assert.Equal(t, "0.3333333333333333", fmt.Sprintf("%v", scalar))

	var list any

	require.NoError(t, unmarshalOutputValue(`[1000000, 9007199254740993, 1.5, "a", `+thirdLiteral+`]`, &list))

	items, err := parseListOutputTerraform(list.([]any))
	require.NoError(t, err)
	assert.Equal(t, []string{"1000000", "9007199254740993", "1.5", "a", "0.3333333333333333"}, items)

	m := map[string]any{}

	require.NoError(t, unmarshalOutputValue(`{"a":1000000,"b":9007199254740993,"c":true,"d":`+thirdLiteral+`}`, &m))
	assert.Equal(t, map[string]string{"a": "1000000", "b": "9007199254740993", "c": "true", "d": "0.3333333333333333"}, stringifyOutputMap(m))
}

func TestCleanJSONKeepsDecimalLiteral(t *testing.T) {
	t.Parallel()

	out, err := cleanJSON(`{"a":` + thirdLiteral + `}`)
	require.NoError(t, err)
	assert.Contains(t, out, thirdLiteral)
}

func TestUnmarshalUseNumberRejectsTrailingData(t *testing.T) {
	t.Parallel()

	var v any

	require.Error(t, unmarshalUseNumber(`{"a":1} {"b":2}`, &v))
}
