//go:build phpx

package phpx

import (
	"fmt"

	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\ClosureNamed`, registerNamedClosure)
}

// registerNamedClosure makes Closure::fromCallable keep the declaration it was
// made from, which ReflectionFunction reads back; a value the runtime cannot
// describe keeps the resolved call alone.
func registerNamedClosure(rt *runner.Runtime) {
	rt.RegisterFunc("Closure::fromCallable", func(callback any) (any, error) {
		if runner.PhpxIsClosure(callback) {
			return callback, nil
		}
		if out, ok := rt.PhpxFromCallable(callback); ok {
			return out, nil
		}
		fn, ok := rt.Callable(callback)
		if !ok {
			return nil, fmt.Errorf("Closure::fromCallable(): argument #1 ($callback) is not callable")
		}
		return rt.NewCallable(fn), nil
	})
}
