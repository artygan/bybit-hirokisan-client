package testhelper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// anyShape is the shape of a null: it says nothing about the type, so it matches everything.
const anyShape = "any"

// mapKey replaces the keys of an object that is a map, such as fees by coin.
const mapKey = "*"

// decode keeps the numbers as they are written.
func decode(data []byte) (value any, err error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}

	return value, nil
}

// shapeOf replaces the values with the names of their types. A list keeps one item with the fields of all its items.
func shapeOf(value any) any {
	switch v := value.(type) {
	case map[string]any:
		shape := make(map[string]any, len(v))

		for key, item := range v {
			if isMap(v) {
				key = mapKey
			}

			shape[key] = mergeShapes(shape[key], shapeOf(item))
		}

		return shape
	case []any:
		var item any
		for _, i := range v {
			item = mergeShapes(item, shapeOf(i))
		}

		if item == nil {
			return []any{}
		}

		return []any{item}
	case string:
		return "string"
	case json.Number:
		return "number"
	case bool:
		return "bool"
	default:
		return anyShape
	}
}

// isMap tells a map from a struct: the keys of the maps in the responses are coins.
func isMap(object map[string]any) bool {
	for key := range object {
		if key != strings.ToUpper(key) {
			return false
		}
	}

	return len(object) != 0
}

// mergeShapes adds to a what only b knows: the fields, the item of an empty list, the type of a null.
func mergeShapes(a, b any) any {
	switch {
	case a == nil || a == anyShape:
		return b
	case b == nil || b == anyShape:
		return a
	}

	switch a := a.(type) {
	case map[string]any:
		if b, ok := b.(map[string]any); ok {
			merged := maps.Clone(a)
			for key, item := range b {
				merged[key] = mergeShapes(merged[key], item)
			}

			return merged
		}
	case []any:
		if b, ok := b.([]any); ok {
			if len(a) == 0 || len(b) == 0 {
				return slices.Concat(a, b)
			}

			return []any{mergeShapes(a[0], b[0])}
		}
	}

	return a
}

// diffShapes returns the differences between the shape of the golden file and that of the response. An empty list, an
// empty map and a null on either side match everything.
func diffShapes(path string, want, got any) (diffs []string) {
	if want == anyShape || got == anyShape {
		return nil
	}

	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			break
		}

		if _, ok := w[mapKey]; ok && len(g) == 0 {
			return nil
		}

		if _, ok := g[mapKey]; ok && len(w) == 0 {
			return nil
		}

		for _, key := range slices.Sorted(maps.Keys(w)) {
			if item, ok := g[key]; ok {
				diffs = append(diffs, diffShapes(path+"."+key, w[key], item)...)
			} else {
				diffs = append(diffs, path+"."+key+": missing in the response")
			}
		}

		for _, key := range slices.Sorted(maps.Keys(g)) {
			if _, ok := w[key]; !ok {
				diffs = append(diffs, path+"."+key+": not in the golden file")
			}
		}

		return diffs
	case []any:
		g, ok := got.([]any)
		if !ok {
			break
		}

		if len(w) == 0 || len(g) == 0 {
			return nil
		}

		return diffShapes(path+"[]", w[0], g[0])
	default:
		if want == got {
			return nil
		}
	}

	return []string{fmt.Sprintf("%s: want %s, got %s", path, kind(want), kind(got))}
}

func kind(shape any) string {
	switch s := shape.(type) {
	case map[string]any:
		return "object"
	case []any:
		return "list"
	default:
		return fmt.Sprint(s)
	}
}

// omitted are the fields which the client leaves out when they are empty. Their values are still checked.
var omitted = map[string]bool{"extraFees": true, "rpiTakerAccess": true, "rpiMatchedQty": true}

// lostData returns the fields and the values of the raw result which the decoded one does not have. It ignores where
// they are, because some results are reshaped: a kline is a list in the response and a struct in the client.
func lostData(raw, decoded any) (lost []string) {
	keys, values := map[string]bool{}, map[string]bool{}

	walk("", decoded, func(_, key string) { keys[key] = true }, func(_, value string) { values[value] = true })
	walk("", raw, func(path, key string) {
		if !keys[key] && !omitted[key] {
			lost = append(lost, path+": the field is lost")
			keys[key] = true
		}
	}, func(path, value string) {
		if !values[value] {
			lost = append(lost, fmt.Sprintf("%s: the value %q is lost", path, value))
		}
	})

	return lost
}

// walk visits the keys of the objects and the values which are not empty.
func walk(path string, value any, onKey, onValue func(path, text string)) {
	switch v := value.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			onKey(path+"."+key, key)
			walk(path+"."+key, v[key], onKey, onValue)
		}
	case []any:
		for _, item := range v {
			walk(path+"[]", item, onKey, onValue)
		}
	case string, json.Number:
		if text := normalize(fmt.Sprint(v)); text != "" && text != "0" {
			onValue(path, text)
		}
	}
}

// normalize makes the different spellings of a number equal, such as 0.10 and 0.1.
func normalize(text string) string {
	if number, err := strconv.ParseFloat(text, 64); err == nil {
		return strconv.FormatFloat(number, 'g', -1, 64)
	}

	return text
}

// fillUnknown replaces the nulls, the empty lists and the empty maps of a shape with what a previous one knows.
func fillUnknown(shape, previous any) any {
	switch s := shape.(type) {
	case map[string]any:
		p, ok := previous.(map[string]any)
		if !ok {
			return shape
		}

		if _, ok := p[mapKey]; ok && len(s) == 0 {
			return previous
		}

		filled := maps.Clone(s)
		for key, item := range s {
			filled[key] = fillUnknown(item, p[key])
		}

		return filled
	case []any:
		p, ok := previous.([]any)
		if !ok || len(p) == 0 {
			return shape
		}

		if len(s) == 0 {
			return previous
		}

		return []any{fillUnknown(s[0], p[0])}
	}

	if shape == anyShape && previous != nil {
		return previous
	}

	return shape
}
