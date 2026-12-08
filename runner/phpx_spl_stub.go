//go:build !phpx

package runner

import (
	"github.com/titpetric/phpx/model"
)

// phpxInstallSPL adds nothing untagged.
func (rt *Runtime) phpxInstallSPL(_ map[string]any) {}

// phpxArrayAccessSet writes through no ArrayAccess untagged.
func (rt *Runtime) phpxArrayAccessSet(_ *model.Index, _ any, _ string, _ any, _ *Scope) (bool, error) {
	return false, nil
}

// phpxArrayAccessGet reads through no offsetGet untagged.
func (rt *Runtime) phpxArrayAccessGet(_, _ any) (any, bool, error) { return nil, false, nil }

// phpxArrayAccessElementWrite reaches through no by-reference offset untagged.
func (rt *Runtime) phpxArrayAccessElementWrite(_ *model.Index, _ string, _ model.Expr, _ *Scope) (bool, any, error) {
	return false, nil, nil
}

// phpxArrayAccessUnset calls no offsetUnset untagged.
func (rt *Runtime) phpxArrayAccessUnset(_, _ any) bool { return false }

// phpxForeachObject iterates no Traversable untagged.
func (rt *Runtime) phpxForeachObject(_ *model.Object, _ func(k, v any) bool) (bool, error) {
	return false, nil
}

func (rt *Runtime) phpxListPart(_ *model.Object, _ int64) any { return nil }

// phpxCoalesceElement reaches through no ArrayAccess untagged.
func (rt *Runtime) phpxCoalesceElement(_, _ any, _ model.Expr, _ *Scope) (any, bool, error) {
	return nil, false, nil
}
