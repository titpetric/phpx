//go:build phpx

package runner

import "testing"

// TestPhpxLooseEqual covers the pairs a binding compares with php's ==, as
// php 8.4 answers them.
func TestPhpxLooseEqual(t *testing.T) {
	t.Parallel()

	cases := []struct {
		a, b any
		want bool
	}{
		{int64(1), "1", true},
		{int64(1), 1.0, true},
		{int64(1), true, true},
		{int64(0), false, true},
		{nil, false, true},
		{nil, "", true},
		{"abc", int64(0), false},
		{int64(2), int64(1), false},
	}
	for _, tc := range cases {
		if got := PhpxLooseEqual(tc.a, tc.b); got != tc.want {
			t.Errorf("%#v == %#v = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
