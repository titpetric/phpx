//go:build phpx

package ps_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/internal/testutil"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib"
)

// newStreamRuntime returns a runtime with the late type bindings installed,
// which is what get_resource_type needs.
func newStreamRuntime(t *testing.T) *runner.Runtime {
	t.Helper()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	stdlib.RegisterFS(rt, t.TempDir())
	return rt
}

func callStreamContext(t *testing.T, rt *runner.Runtime, name string, args ...any) any {
	t.Helper()
	fn, ok := rt.Callable(name)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	got, err := fn(args...)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return got
}

func at(a *model.Array, key any) any {
	v, _ := a.Get(key)
	return v
}

func streamArray(pairs ...any) *model.Array {
	out := model.NewArray()
	for i := 0; i+1 < len(pairs); i += 2 {
		out.Set(pairs[i], pairs[i+1])
	}
	return out
}

func TestStreamContext(t *testing.T) {
	t.Parallel()

	t.Run("a context round-trips its options", func(t *testing.T) {
		rt := newStreamRuntime(t)
		options := streamArray("http", streamArray("user_agent", "Dompdf"))
		ctx := callStreamContext(t, rt, "stream_context_create", options)
		if got := callStreamContext(t, rt, "get_resource_type", ctx); got != "stream-context" {
			t.Errorf("get_resource_type answered %v, want stream-context", got)
		}
		if got := callStreamContext(t, rt, "is_resource", ctx); got != true {
			t.Error("is_resource is false for a stream context")
		}
		got, ok := callStreamContext(t, rt, "stream_context_get_options", ctx).(*model.Array)
		if !ok {
			t.Fatal("stream_context_get_options did not answer an array")
		}
		httpValue, _ := got.Get("http")
		http, ok := httpValue.(*model.Array)
		if !ok || at(http, "user_agent") != "Dompdf" {
			t.Errorf("stream_context_get_options answered %v, want the http user agent", got)
		}
	})

	t.Run("a context copies its options", func(t *testing.T) {
		rt := newStreamRuntime(t)
		options := streamArray("http", streamArray("user_agent", "Dompdf"))
		ctx := callStreamContext(t, rt, "stream_context_create", options)
		nested, _ := options.Get("http")
		nested.(*model.Array).Set("user_agent", "changed")
		got := callStreamContext(t, rt, "stream_context_get_options", ctx).(*model.Array)
		httpValue, _ := got.Get("http")
		http, ok := httpValue.(*model.Array)
		if !ok || at(http, "user_agent") != "Dompdf" {
			t.Error("a write to the script's array reached the context")
		}
	})

	t.Run("set_option writes one wrapper option", func(t *testing.T) {
		rt := newStreamRuntime(t)
		ctx := callStreamContext(t, rt, "stream_context_create")
		if got := callStreamContext(t, rt, "stream_context_set_option", ctx, "http", "user_agent", "Dompdf"); got != true {
			t.Errorf("stream_context_set_option answered %v, want true", got)
		}
		if got := callStreamContext(t, rt, "stream_context_set_option", ctx, streamArray("ssl", streamArray("verify_peer", false))); got != true {
			t.Errorf("the options-array form answered %v, want true", got)
		}
		got := callStreamContext(t, rt, "stream_context_get_options", ctx).(*model.Array)
		httpValue, _ := got.Get("http")
		http, ok := httpValue.(*model.Array)
		if !ok || at(http, "user_agent") != "Dompdf" {
			t.Error("the wrapper-option form did not write the option")
		}
		sslValue, _ := got.Get("ssl")
		ssl, ok := sslValue.(*model.Array)
		if !ok || at(ssl, "verify_peer") != false {
			t.Error("the options-array form did not write the option")
		}
	})

	t.Run("params answer the notification and the options", func(t *testing.T) {
		rt := newStreamRuntime(t)
		ctx := callStreamContext(t, rt, "stream_context_create", streamArray("http", streamArray("user_agent", "Dompdf")), streamArray("notification", nil))
		if got := callStreamContext(t, rt, "stream_context_set_params", ctx, streamArray("notification", "callback")); got != true {
			t.Errorf("stream_context_set_params answered %v, want true", got)
		}
		got := callStreamContext(t, rt, "stream_context_get_params", ctx).(*model.Array)
		if notification, _ := got.Get("notification"); notification != "callback" {
			t.Errorf("notification is %v, want callback", notification)
		}
		optionsValue, _ := got.Get("options")
		options, ok := optionsValue.(*model.Array)
		if !ok {
			t.Error("get_params carries no options")
		}
		httpValue, _ := options.Get("http")
		http, ok := httpValue.(*model.Array)
		if !ok || at(http, "user_agent") != "Dompdf" {
			t.Error("get_params carries no http options")
		}
	})

	t.Run("one default context holds the merged options", func(t *testing.T) {
		rt := newStreamRuntime(t)
		if got := callStreamContext(t, rt, "stream_context_set_default", streamArray("http", streamArray("method", "POST"))); got == nil {
			t.Fatal("stream_context_set_default answered no resource")
		}
		got := callStreamContext(t, rt, "stream_context_get_default")
		if got == nil {
			t.Fatal("stream_context_get_default answered no resource")
		}
		options, ok := callStreamContext(t, rt, "stream_context_get_options", got).(*model.Array)
		if !ok {
			t.Fatal("get_default answered no array")
		}
		httpValue, _ := options.Get("http")
		http, ok := httpValue.(*model.Array)
		if !ok || at(http, "method") != "POST" {
			t.Error("stream_context_get_default did not keep the default options")
		}
	})
}
