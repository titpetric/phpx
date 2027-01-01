//go:build phpx

package runner

import "testing"

// TestRuntime_PhpxSetEntrypoint pins that an inline program keeps the name php
// prints, without a path root.
func TestRuntime_PhpxSetEntrypoint(t *testing.T) {
	rt := &Runtime{}
	rt.PhpxSetEntrypoint("Command line code")
	if rt.entrypoint != "Command line code" {
		t.Errorf("entrypoint = %q, want %q", rt.entrypoint, "Command line code")
	}
}
