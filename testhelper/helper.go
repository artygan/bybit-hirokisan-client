package testhelper

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Compare :
func Compare(
	t *testing.T,
	want any,
	got any,
) {
	t.Helper()

	assert.JSONEq(t, string(convertToJSON(want)), string(convertToJSON(got)))
}

func convertToJSON(src any) []byte {
	res, _ := json.MarshalIndent(src, "", "  ")
	return res
}

//go:fix inline
func Ptr[T any](v T) *T {
	return new(v)
}
