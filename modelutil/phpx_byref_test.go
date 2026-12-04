//go:build phpx

package modelutil

import "testing"

// TestPhpxByRefGetopt pins getopt's third argument, the index of the first
// argument it left unparsed, as an output parameter the binding writes back:
// php's launcher passes a variable and reads what the parse left in it.
func TestPhpxByRefGetopt(t *testing.T) {
	t.Parallel()
	for index, want := range map[int]bool{0: false, 2: true} {
		if got := ByRefArg("getopt", "", index); got != want {
			t.Errorf("ByRefArg(getopt, %d) = %v, want %v", index, got, want)
		}
	}
}
