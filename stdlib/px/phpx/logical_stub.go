//go:build !phpx

package phpx

import (
	"github.com/titpetric/phpx/runner"
)

// init registers __phpx_print where the phpx runtime is absent.
func init() {
	runner.RegisterArea(`Runtime\PX\Logical\Print`, registerPrintStub)
}

// registerPrintStub installs print as echo that answers 1.
func registerPrintStub(rt *runner.Runtime) {
	rt.RegisterFunc("__phpx_print", func(v any) (int64, error) {
		if err := rt.WriteEcho(v); err != nil {
			return 0, err
		}
		return 1, nil
	})
}
