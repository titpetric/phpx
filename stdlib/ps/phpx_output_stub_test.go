//go:build !phpx

package ps

import (
	"testing"
)

// TestPhpxOutputUntagged pins that the untagged stub names no resource.
func TestPhpxOutputUntagged(t *testing.T) {
	t.Parallel()
	if _, _, ok := phpxResourceDump("a value"); ok {
		t.Fatal("the untagged build named a resource")
	}
}
