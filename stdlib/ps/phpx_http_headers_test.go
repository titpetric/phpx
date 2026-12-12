//go:build phpx

package ps_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/internal/testutil"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib"
)

func TestPhpxHTTPHeaders(t *testing.T) {
	t.Parallel()

	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	for _, name := range []string{"http_get_last_response_headers", "http_clear_last_response_headers"} {
		fn, ok := rt.Callable(name)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		got, err := fn()
		if err != nil || got != nil {
			t.Errorf("%s answered %v, %v; want no headers", name, got, err)
		}
	}
}
