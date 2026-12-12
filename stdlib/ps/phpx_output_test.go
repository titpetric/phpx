//go:build phpx

package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpx/internal/testutil"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib"
)

func TestPhpxResourceDump(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	stdlib.RegisterFS(rt, t.TempDir())

	open, ok := rt.Callable("fopen")
	if !ok {
		t.Fatal("fopen is not registered")
	}
	handle, err := open("php://memory", "w+")
	if err != nil || handle == nil {
		t.Fatalf("fopen: %v", err)
	}
	dump, ok := rt.Callable("var_dump")
	if !ok {
		t.Fatal("var_dump is not registered")
	}
	if _, err := dump(handle); err != nil {
		t.Fatalf("var_dump: %v", err)
	}
	got := out.String()
	if !strings.HasPrefix(got, "resource(") || !strings.Contains(got, ") of type (stream)\n") {
		t.Errorf("var_dump wrote %q, want a resource line", got)
	}
}
