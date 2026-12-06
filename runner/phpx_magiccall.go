//go:build phpx

package runner

import (
	"slices"

	"github.com/titpetric/phpx/model"
)

// phpxMagicCall sends a call to a method the class does not declare to its
// __call($name, $arguments), as php does.
func (rt *Runtime) phpxMagicCall(obj *model.Object, method string, args []any, scope *Scope) (any, bool, error) {
	decl, ok := rt.phpxMethod(obj.Class, "__call")
	if !ok {
		return nil, false, nil
	}
	list := model.NewArraySize(len(args))
	for _, a := range slices.Clone(args) {
		list.Append(a)
	}
	defer rt.phpxQuietSuspend()()
	out, err := rt.invokeMethod(obj, decl, []any{method, list}, scope)
	return out, true, err
}

// phpxMagicCallStatic answers `Class::name(...)` through __callStatic when the
// class declares no such method.
func (rt *Runtime) phpxMagicCallStatic(class *model.Class, called, method string, args []any, scope *Scope) (any, bool, error) {
	decl, ok := rt.phpxMethod(class, "__callStatic")
	if !ok {
		return nil, false, nil
	}
	list := model.NewArraySize(len(args))
	for _, a := range slices.Clone(args) {
		list.Append(a)
	}
	defer rt.phpxQuietSuspend()()
	out, err := rt.invokeStatic(class, called, decl, []any{method, list}, scope)
	return out, true, err
}
