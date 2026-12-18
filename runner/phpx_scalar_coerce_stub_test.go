//go:build !phpx

package runner

import (
	"reflect"
	"testing"
)

// TestPhpxCoerceScalarStub pins the untagged build: no argument is converted,
// so a numeric string keeps the refusal coerceArg's strict path answers.
func TestPhpxCoerceScalarStub(t *testing.T) {
	t.Parallel()
	if got, ok := phpxCoerceScalar(reflect.TypeOf(int64(0)), "2026"); ok {
		t.Fatalf("phpxCoerceScalar = %v, want the value unchanged untagged", got)
	}
}
