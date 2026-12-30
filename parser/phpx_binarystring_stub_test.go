//go:build !phpx

package parser

import (
	"testing"
)

// TestPhpxBinaryStringUntagged pins that the untagged lexer reads no binary prefix.
func TestPhpxBinaryStringUntagged(t *testing.T) {
	t.Parallel()
	if (&lexer{src: "b'x'"}).phpxBinaryStringStart() {
		t.Error("untagged lexer opened a binary string prefix")
	}
}
