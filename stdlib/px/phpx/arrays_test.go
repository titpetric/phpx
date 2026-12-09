//go:build phpx

package phpx

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

func TestArrayKeysFilter(t *testing.T) {
	rt := mustNew(t, io.Discard, runner.Options{})
	registerPhpxArrayKeys(rt)
	fn, ok := rt.Callable("array_keys")
	if !ok {
		t.Fatal("array_keys is not registered")
	}
	values := model.NewArray()
	values.Set("a", int64(1))
	values.Set("b", int64(2))
	values.Set("c", int64(1))
	keys := func(got any, err error) []any {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return got.([]any)
	}
	if got := keys(fn(values)); len(got) != 3 || got[0] != "a" || got[2] != "c" {
		t.Fatalf("all keys = %v", got)
	}
	if got := keys(fn(values, int64(1))); len(got) != 2 || got[0] != "a" || got[1] != "c" {
		t.Fatalf("loose filter = %v", got)
	}
	if got := keys(fn(values, "1", true)); len(got) != 0 {
		t.Fatalf("strict filter = %v", got)
	}
}
