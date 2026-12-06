//go:build !phpx

package runner

import (
	"github.com/titpetric/phpx/model"
)

// phpxPrivateMethod answers nothing untagged: upstream dispatches on the
// instance's class alone.
func (rt *Runtime) phpxPrivateMethod(_ *Scope, _ *model.Class, _ string) (*model.Class, *model.FuncDecl, bool) {
	return nil, nil, false
}
