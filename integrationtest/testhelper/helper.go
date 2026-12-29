package testhelper

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Compare checks the decoded result of the last request, got: the client must not lose anything of the response, and
// the structure must be that of the golden file. The values are not compared with the golden file.
func Compare(
	t *testing.T,
	goldenFilename string,
	got []byte,
) {
	t.Helper()

	decoded, err := decode(got)
	require.NoError(t, err)

	if len(lastResult) != 0 {
		raw, err := decode(lastResult)
		require.NoError(t, err)
		assert.Empty(t, firstItems(lostData(raw, decoded)), "the client loses a part of the response")
	}

	CompareShape(t, goldenFilename, got)
}

// CompareShape checks only the structure of got against the golden file.
func CompareShape(
	t *testing.T,
	goldenFilename string,
	got []byte,
) {
	t.Helper()

	if updating() {
		return
	}

	golden, err := os.ReadFile(goldenFilename)
	if errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no golden file %s, record it with BYBIT_TEST_UPDATED=true", goldenFilename)
		return
	}

	require.NoError(t, err)

	want, err := decode(golden)
	require.NoError(t, err)

	decoded, err := decode(got)
	require.NoError(t, err)

	assert.Empty(t, diffShapes("", want, shapeOf(decoded)), "the structure is not that of %s", goldenFilename)
}

// firstItems keeps the message of a failed test readable: a broken list loses the same fields in each item.
func firstItems(items []string) []string {
	return items[:min(20, len(items))]
}

// SaveToFile :
func SaveToFile(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}

	return os.WriteFile(name, b, 0o644)
}

// ConvertToJSON :
func ConvertToJSON(src any) []byte {
	res, _ := json.MarshalIndent(src, "", "  ")
	return res
}

func updating() bool {
	return os.Getenv("BYBIT_TEST_UPDATED") == "true"
}

// UpdateFile writes the structure of b to the golden file if BYBIT_TEST_UPDATED is true. What is unknown this time,
// such as the items of an empty list, is taken from the previous golden file.
func UpdateFile(t *testing.T, filename string, b []byte) {
	t.Helper()

	if !updating() {
		return
	}

	decoded, err := decode(b)
	require.NoError(t, err)

	shape := shapeOf(decoded)

	if golden, err := os.ReadFile(filename); err == nil {
		previous, err := decode(golden)
		require.NoError(t, err)

		shape = fillUnknown(shape, previous)
	}

	require.NoError(t, SaveToFile(filename, append(ConvertToJSON(shape), '\n')))
	t.Log("golden file updated")
}
