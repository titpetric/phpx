//go:build phpx

package runner

import (
	"reflect"
	"testing"
)

// TestPhpxCoerceScalarNumericString pins php's coercive mode at the host-call
// boundary: a numeric string and a float reach an int parameter, and a string
// that is not numeric is refused.
func TestPhpxCoerceScalarNumericString(t *testing.T) {
	t.Parallel()
	intType := reflect.TypeOf(int64(0))
	got, ok := coerceArg(intType, "2026")
	if !ok || got.Int() != 2026 {
		t.Fatalf("coerceArg(int, \"2026\") = %v, %v; want 2026", got, ok)
	}
	got, ok = coerceArg(intType, 4.9)
	if !ok || got.Int() != 4 {
		t.Fatalf("coerceArg(int, 4.9) = %v, %v; want 4", got, ok)
	}
	if got, ok := coerceArg(intType, "three"); ok {
		t.Fatalf("coerceArg(int, \"three\") = %v, want a refusal", got)
	}
}
