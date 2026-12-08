//go:build !phpx

package runner

import (
	"github.com/titpetric/phpx/model"
)

// PhpxTraceString answers the untagged build, which records no trace.
func PhpxTraceString(any) string { return "#0 {main}" }

// phpxCheckParam answers the untagged build, which keeps parameter types dynamic.
func (rt *Runtime) phpxCheckParam(_ *model.FuncDecl, _ model.Param, _ int, v any, _ *Scope) (any, error) {
	return v, nil
}
