//go:build phpx

package parser

import (
	"testing"
)

// TestPhpxBinaryStringParses covers php's `b` and `B` prefixes on quoted
// strings, interpolated strings and heredocs, whose value is the unprefixed
// literal since php 7.
func TestPhpxBinaryStringParses(t *testing.T) {
	for _, src := range []string{
		"<?php $a = b'foo';\n",
		"<?php $a = B\"bar\";\n",
		"<?php $a = b\"foo $bar\";\n",
		"<?php $a = b<<<EOT\nhi $x\nEOT;\n",
		"<?php $a = B<<<'EOT'\nraw $x\nEOT;\n",
		"<?php echo b'x' . B\"y\";\n",
	} {
		if _, err := ParseFile("t.php", src); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
}

// TestPhpxBinaryStringOnlyBeforeLiteral pins that a word beginning with b is
// still an identifier.
func TestPhpxBinaryStringOnlyBeforeLiteral(t *testing.T) {
	for _, src := range []string{
		"<?php $base = 1; echo base;\n",
		"<?php $a = b;\n",
		"<?php break;\n",
	} {
		if _, err := ParseFile("t.php", src); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
}
