//go:build !phpx

package runner

import (
	"testing"
)

// TestRuntime_PhpxSetEntrypointStub pins the untagged build's path-rooted name.
func TestRuntime_PhpxSetEntrypointStub(t *testing.T) {
	rt := &Runtime{}
	rt.PhpxSetEntrypoint("Command line code")
	if rt.entrypoint != "/Command line code" {
		t.Errorf("entrypoint = %q, want %q", rt.entrypoint, "/Command line code")
	}
}
