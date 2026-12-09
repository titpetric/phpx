package runner

import (
	"testing"
)

// TestPhpxArithFast covers the shapes the fast path answers and the ones it
// leaves to the general path. Every answered value is php 8.4's.
func TestPhpxArithFast(t *testing.T) {
	t.Parallel()

	ints := []struct {
		op   string
		a, b int64
		want any
	}{
		{"+", 7, 3, int64(10)},
		{"-", 7, 3, int64(4)},
		{"*", 7, 3, int64(21)},
		{"/", 7, 2, 3.5},
		{"/", 6, 3, int64(2)},
		{"%", 7, 3, int64(1)},
	}
	for _, tc := range ints {
		got, ok, err := phpxArithFast(tc.op, tc.a, tc.b)
		if !ok || err != nil {
			t.Errorf("%d %s %d: ok = %v, err = %v", tc.a, tc.op, tc.b, ok, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%d %s %d = %#v, want %#v", tc.a, tc.op, tc.b, got, tc.want)
		}
	}

	floats := []struct {
		op   string
		a, b float64
		want float64
	}{
		{"+", 1.5, 2.5, 4},
		{"-", 1.5, 2.5, -1},
		{"*", 1.5, 2.5, 3.75},
		{"/", 1.5, 2.5, 0.6},
	}
	for _, tc := range floats {
		got, ok, err := phpxArithFast(tc.op, tc.a, tc.b)
		if !ok || err != nil {
			t.Errorf("%v %s %v: ok = %v, err = %v", tc.a, tc.op, tc.b, ok, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%v %s %v = %#v, want %v", tc.a, tc.op, tc.b, got, tc.want)
		}
	}

	for _, tc := range []struct {
		op   string
		a, b any
	}{
		{"/", int64(1), int64(0)},
		{"%", int64(1), int64(0)},
		{"/", 1.0, 0.0},
	} {
		if _, ok, err := phpxArithFast(tc.op, tc.a, tc.b); !ok || err == nil {
			t.Errorf("%v %s %v: ok = %v, err = %v, want a DivisionByZeroError", tc.a, tc.op, tc.b, ok, err)
		}
	}

	// A shape the general path owns stays untouched.
	for _, tc := range []struct {
		op   string
		a, b any
	}{
		{"+", "7", 3},
		{"+", int64(7), 3.0},
		{"**", int64(2), int64(3)},
	} {
		if _, ok, err := phpxArithFast(tc.op, tc.a, tc.b); ok || err != nil {
			t.Errorf("%v %s %v: ok = %v, err = %v, want the general path", tc.a, tc.op, tc.b, ok, err)
		}
	}
}
