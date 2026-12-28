package testhelper

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Compare :
func Compare(
	t *testing.T,
	goldenFilename string,
	got []byte,
) {
	t.Helper()

	switch _, err := os.Stat(goldenFilename); {
	case err == nil:
		want, err := os.ReadFile(goldenFilename)
		require.NoError(t, err)

		assert.JSONEq(t, string(want), string(got))
	case errors.Is(err, os.ErrNotExist):
		// noop
	default:
		t.Log(string(got))
		t.Error(fmt.Errorf("unexpected error happened: %w", err))
	}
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

// UpdateFile :
func UpdateFile(t *testing.T, filename string, b []byte) {
	t.Helper()

	var updated bool

	updatedString, ok := os.LookupEnv("BYBIT_TEST_UPDATED")
	if ok && updatedString == "true" {
		updated = true
	}

	if updated {
		require.NoError(t, SaveToFile(filename, b))
		t.Log("golden file updated")
	}
}

// Ptr returns a pointer to v, for the optional request params.
//
//go:fix inline
func Ptr[T any](v T) *T {
	return new(v)
}
