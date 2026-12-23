//go:build !phpx

package runner

import (
	"testing"
)

// TestPhpxArithmeticStubBuilds pins that the untagged build coerces no operand.
func TestPhpxArithmeticStubBuilds(t *testing.T) {
	t.Parallel()
	if err := phpxArithTypeError("+", int64(1), "x"); err != nil {
		t.Errorf("untagged arithmetic error = %v", err)
	}
}
