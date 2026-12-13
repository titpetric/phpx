//go:build phpx

package runner

import (
	"bytes"
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestPhpxIdenticalCollections covers === between a binding's Go collection and
// the *model.Array an array literal builds. php sees one array either way, so
// array_values() of a list compares identical to the list, nested values
// included, and a map compares by its key/value pairs.
func TestPhpxIdenticalCollections(t *testing.T) {
	literal := model.NewArraySize(1)
	literal.Append("LEXICAL_ONLY")

	slice := []any{"LEXICAL_ONLY"}
	nestedSlice := model.NewArraySize(1)
	nestedSlice.Append(slice)
	nestedLiteral := model.NewArraySize(1)
	inner := model.NewArraySize(1)
	inner.Append("LEXICAL_ONLY")
	nestedLiteral.Append(inner)

	keyed := map[string]any{"a": int64(1)}
	keyedArray := model.NewArray()
	keyedArray.Set("a", int64(1))
	otherKeyedArray := model.NewArray()
	otherKeyedArray.Set("a", int64(2))

	// Two empty Go streams are deeply equal, and php calls them two resources
	// that are not identical.
	streamA, streamB := &bytes.Buffer{}, &bytes.Buffer{}

	for _, tc := range []struct {
		name string
		a, b any
		want bool
	}{
		{"a go slice against a model array", slice, literal, true},
		{"a model array against a go slice", literal, slice, true},
		{"a go slice against a go slice", slice, []any{"LEXICAL_ONLY"}, true},
		{"nested go slices against nested arrays", nestedSlice, nestedLiteral, true},
		{"a go map against a model array", keyed, keyedArray, true},
		{"a go map against another model array", keyed, otherKeyedArray, false},
		{"a []byte stays a string", []byte("LEXICAL_ONLY"), "LEXICAL_ONLY", true},
		{"a go slice is no string", slice, "LEXICAL_ONLY", false},
		{"two empty streams are distinct", streamA, streamB, false},
		{"a stream against itself", streamA, streamA, true},
		{"a stream is no string", streamA, "LEXICAL_ONLY", false},
	} {
		if got := phpIdentical(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: phpIdentical() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
