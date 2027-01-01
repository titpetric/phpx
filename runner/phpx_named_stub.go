//go:build !phpx

package runner

import (
	"reflect"

	"github.com/titpetric/phpx/model"
)

// phpxAppendSlice grows no native slice untagged.
func (rt *Runtime) phpxAppendSlice(_ *model.Index, _, _ any, _ *Scope) (any, bool, error) {
	return nil, false, nil
}

// phpxNamedArgs binds nothing by name untagged.
func (rt *Runtime) phpxNamedArgs(_ *model.FuncDecl, args []any, _ *Scope) ([]any, error) {
	return args, nil
}

// phpxBareArgs leaves the arguments alone untagged.
func phpxBareArgs(args []any) []any { return args }

// phpxEntryArgs leaves the arguments alone untagged.
func phpxEntryArgs(args []any, _ any) []any { return args }

// phpxArgsValue answers the frame's own slice untagged.
func phpxArgsValue(args []any) any { return args }

// phpxOwnedArray keeps a Go slice as upstream does.
func phpxOwnedArray(v any) any { return v }

// phpxOwned keeps a Go slice as upstream does.
func (rt *Runtime) phpxOwned(v any) any { return v }

// phpxVariadicAppend appends the argument untagged.
func phpxVariadicAppend(rest *model.Array, arg any) { rest.Append(arg) }

// phpxVariadicCheckArg checks the argument as it came untagged.
func phpxVariadicCheckArg(arg any) any { return arg }

// phpxVariadicCheckedArg keeps the argument as it came untagged.
func phpxVariadicCheckedArg(_, value any) any { return value }

// phpxCopyRead shares the array untagged.
func phpxCopyRead(_ model.Expr, v any) any { return v }

// phpxSplitBase reads the base as it is untagged, where an array is a handle.
func (rt *Runtime) phpxSplitBase(e model.Expr, scope *Scope) (any, error) {
	return rt.Eval(e, scope)
}

// phpxBindArray binds the argument as it came untagged.
func phpxBindArray(_ *model.FuncDecl, _ string, arg any) any { return arg }

// phpxInstallArgs adds nothing untagged.
func (rt *Runtime) phpxInstallArgs(_ map[string]any, _ *scopeRef) {}

// phpxMethodArgs leaves the arguments alone untagged.
func phpxMethodArgs(_ reflect.Type, args []any) []any { return args }
