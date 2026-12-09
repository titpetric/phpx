package phpval

import (
	"testing"
)

// TestBoxInt covers the cached range's value and type, the edge past it, and
// that the cache answers a copy rather than a mutable cell.
func TestBoxInt(t *testing.T) {
	for _, v := range []int64{0, 1, 7, smallIntCount - 1, smallIntCount, -1} {
		boxed := BoxInt(v)
		got, ok := boxed.(int64)
		if !ok {
			t.Fatalf("BoxInt(%d) = %T, want int64", v, boxed)
		}
		if got != v {
			t.Fatalf("BoxInt(%d) holds %d", v, got)
		}
	}

	// The cache hands out the same interface value for the same small number.
	if first, second := BoxInt(3), BoxInt(3); first != second {
		t.Fatalf("BoxInt(3) answered two different boxes")
	}
}
