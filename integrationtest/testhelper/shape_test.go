package testhelper

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decodeShape(t *testing.T, data string) any {
	t.Helper()

	value, err := decode([]byte(data))
	require.NoError(t, err)

	return shapeOf(value)
}

func TestShapeOf(t *testing.T) {
	for _, tt := range []struct {
		name, data, want string
	}{
		{"values", `{"a":"1","b":2,"c":true,"d":null}`, `{"a":"string","b":"number","c":"bool","d":"any"}`},
		{"list keeps the fields of all items", `[{"a":"1","n":null},{"b":2,"n":"x"}]`, `[{"a":"string","b":"number","n":"string"}]`},
		{"nested lists", `[["1"],[]]`, `[["string"]]`},
		{"empty list", `{"list":[]}`, `{"list":[]}`},
		{"map of coins", `{"fees":{"USDT":"1","BTC":"2"}}`, `{"fees":{"*":"string"}}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.JSONEq(t, tt.want, string(ConvertToJSON(decodeShape(t, tt.data))))
		})
	}
}

func TestDiffShapes(t *testing.T) {
	for _, tt := range []struct {
		name, want, got string
		diffs           []string
	}{
		{"other values", `{"a":"1","list":[{"b":1}]}`, `{"a":"2","list":[{"b":3},{"b":4}]}`, nil},
		{"unknown on one side", `{"list":[],"n":null,"m":{}}`, `{"list":[1],"n":"x","m":{"BTC":"1"}}`, nil},
		{"lost field", `{"list":[{"a":"1","b":"2"}]}`, `{"list":[{"a":"1"}]}`, []string{".list[].b: missing in the response"}},
		{"new field", `{"a":"1"}`, `{"a":"1","b":"2"}`, []string{".b: not in the golden file"}},
		{"other type", `{"a":"1","b":[]}`, `{"a":1,"b":{}}`, []string{".a: want string, got number", ".b: want list, got object"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.diffs, diffShapes("", decodeShape(t, tt.want), decodeShape(t, tt.got)))
		})
	}
}

func TestLostData(t *testing.T) {
	for _, tt := range []struct {
		name, raw, decoded string
		lost               []string
	}{
		{"same", `{"a":"1","b":[0.10]}`, `{"a":"1","b":[0.1]}`, nil},
		{"list decoded to a struct", `[["1700","5.0"]]`, `[{"time":"1700","price":"5"}]`, nil},
		{"empty values", `{"a":"","b":0,"c":null}`, `{"a":"","b":0,"c":null}`, nil},
		{"empty field with omitempty", `{"extraFees":""}`, `{}`, nil},
		{"value of a field with omitempty", `{"extraFees":"1"}`, `{}`, []string{`.extraFees: the value "1" is lost`}},
		{"lost field", `{"a":"1","b":""}`, `{"a":"1"}`, []string{".b: the field is lost"}},
		{"lost value", `[{"a":"7"}]`, `[{"a":""}]`, []string{`[].a: the value "7" is lost`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := decode([]byte(tt.raw))
			require.NoError(t, err)
			decoded, err := decode([]byte(tt.decoded))
			require.NoError(t, err)

			assert.Equal(t, tt.lost, lostData(raw, decoded))
		})
	}
}

func TestFillUnknown(t *testing.T) {
	shape := fillUnknown(
		decodeShape(t, `{"list":[],"n":null,"m":{},"a":"1","items":[{"x":null}]}`),
		decodeShape(t, `{"list":[{"b":1}],"n":2,"m":{"BTC":"1"},"a":5,"items":[{"x":true}],"removed":"1"}`),
	)

	assert.JSONEq(t,
		`{"list":[{"b":"number"}],"n":"number","m":{"*":"string"},"a":"string","items":[{"x":"bool"}]}`,
		string(ConvertToJSON(shape)),
	)
}
