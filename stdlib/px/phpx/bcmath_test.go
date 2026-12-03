//go:build phpx

package phpx

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/runner"
)

// TestBcmath covers the decimal string arithmetic php's bcmath extension
// answers. The expected values are what php 8.3 printed for the same calls;
// the default scale is bcscale()'s, zero unless the script set another.
func TestBcmath(t *testing.T) {
	rt := runner.New(io.Discard, runner.Options{})
	registerBcmath(rt)
	call := func(name string, args ...any) any {
		fn, ok := rt.Callable(name)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		v, err := fn(args...)
		if err != nil {
			t.Fatalf("%s%v: %v", name, args, err)
		}
		return v
	}

	for _, tc := range []struct {
		name string
		fn   string
		args []any
		want string
	}{
		{"add at the default scale", "bcadd", []any{"1.0", "2.00"}, "3"},
		{"add at an explicit scale", "bcadd", []any{"1.005", "2.00", int64(2)}, "3.00"},
		{"subtract", "bcsub", []any{"5", "8"}, "-3"},
		{"multiply", "bcmul", []any{"1.5", "2.5", int64(2)}, "3.75"},
		{"divide", "bcdiv", []any{"7", "3", int64(4)}, "2.3333"},
		{"modulus drops the fraction", "bcmod", []any{"10.5", "3"}, "1"},
		{"modulus keeps the dividend's sign", "bcmod", []any{"-10", "3"}, "-1"},
		{"power", "bcpow", []any{"2", "10"}, "1024"},
		{"square root", "bcsqrt", []any{"2", int64(5)}, "1.41421"},
		{"exponent notation", "bcadd", []any{"1e2", "1"}, "101"},
	} {
		if got := call(tc.fn, tc.args...); got != tc.want {
			t.Errorf("%s: %s = %q, want %q", tc.name, tc.fn, got, tc.want)
		}
	}

	if got := call("bccomp", "1.0", "1.00"); got != int64(0) {
		t.Errorf("bccomp equal numbers = %v", got)
	}
	if got := call("bccomp", "2", "1"); got != int64(1) {
		t.Errorf("bccomp 2 against 1 = %v", got)
	}
	// bcscale returns the previous scale and changes the default.
	if got := call("bcscale", int64(3)); got != int64(0) {
		t.Errorf("bcscale previous = %v, want 0", got)
	}
	if got := call("bcadd", "1.5", "2.25"); got != "3.750" {
		t.Errorf("bcadd after bcscale(3) = %q", got)
	}
	if got := call("bcscale", int64(0)); got != int64(3) {
		t.Errorf("bcscale restore = %v, want 3", got)
	}
}
