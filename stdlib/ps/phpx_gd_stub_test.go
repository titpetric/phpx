//go:build !phpx

package ps

import (
	"testing"
)

// TestPhpxGDStubUntagged pins that the untagged stub is callable.
func TestPhpxGDStubUntagged(t *testing.T) {
	t.Parallel()
	phpxRegisterGD(nil, gdRoot{})
}
