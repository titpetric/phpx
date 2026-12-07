package bindings

import (
	"os/signal"

	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("os/signal"), func(rt *runner.Runtime) {
		gobind.For("os/signal").
			// Runtime\Go\Os\Signal\Reset restores the default handling of $signals. A signal then ends the process.
			Bind("Reset", signal.Reset).
			Register(rt)
	})
}
