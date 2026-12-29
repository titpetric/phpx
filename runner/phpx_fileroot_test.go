//go:build phpx

package runner

import (
	"io"
	"testing"
)

// TestRuntime_SetFileRoot covers the root the filesystem bindings hand to a
// host binding that writes through the os package.
func TestRuntime_SetFileRoot(t *testing.T) {
	rt := mustNew(t, io.Discard, Options{})
	if got := rt.FileRoot(); got != "" {
		t.Fatalf("FileRoot() = %q before any root is set, want empty", got)
	}
	rt.SetFileRoot("phpx/testdata/functions")
	if got := rt.FileRoot(); got != "phpx/testdata/functions" {
		t.Fatalf("FileRoot() = %q, want the recorded directory", got)
	}
}

// TestRuntime_FileRoot covers reading the root filesystem bindings recorded.
func TestRuntime_FileRoot(t *testing.T) {
	rt := mustNew(t, io.Discard, Options{})
	rt.SetFileRoot("/srv/app")
	if got := rt.FileRoot(); got != "/srv/app" {
		t.Fatalf("FileRoot() = %q, want /srv/app", got)
	}
	rt.SetFileRoot(".")
	if got := rt.FileRoot(); got != "." {
		t.Fatalf("FileRoot() = %q, want the replaced root", got)
	}
}
