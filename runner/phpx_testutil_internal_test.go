package runner

import (
	"io"
	"testing"
)

// mustNew returns a runtime for an internal test; upstream's helper moved to
// runner_test, which this package cannot see.
func mustNew(t testing.TB, w io.Writer, opts Options) *Runtime {
	t.Helper()
	rt, err := New(w, opts)
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	return rt
}

// mustFlatNew returns a flat bytecode runtime, failing the test on a class map
// New refuses.
func mustFlatNew(t testing.TB, w io.Writer, opts Options) *Runtime {
	t.Helper()
	rt, err := NewFlatStack(w, opts)
	if err != nil {
		t.Fatalf("new flat runtime: %v", err)
	}
	return rt
}
