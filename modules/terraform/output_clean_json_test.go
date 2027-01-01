package terraform

import (
	"encoding/json"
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

func TestCleanJSONKeepsDecimalLiteral(t *testing.T) {
	t.Parallel()

	out, err := cleanJSON(`{"a":` + thirdLiteral + `}`)
	require.NoError(t, err)
	assert.Contains(t, out, thirdLiteral)
}
