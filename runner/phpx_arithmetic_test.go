//go:build phpx

package runner

import (
	"testing"
)

// TestPhpxArithmeticStubBuilds builds the tagged arithmetic test target.
func TestPhpxArithmeticStubBuilds(t *testing.T) {
	t.Parallel()
	if err := phpxArithTypeError("+", int64(1), int64(2)); err != nil {
		t.Errorf("numeric operands errored: %v", err)
	}
}
