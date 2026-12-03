//go:build phpx

package runner_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/runner"
)

// mustNew returns a runtime, failing the test on a class map New refuses.
func mustNew(t testing.TB, w io.Writer, opts runner.Options) *runner.Runtime {
	t.Helper()
	rt, err := runner.New(w, opts)
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	return rt
}
