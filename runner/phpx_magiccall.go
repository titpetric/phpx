//go:build phpx

package runner

import (
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner/expr"
)

// phpxMagicCall sends a call to a method the class does not declare to its
// __call($name, $arguments), as php does.
func (rt *Runtime) phpxMagicCall(obj *model.Object, method string, args []any, scope *Scope) (any, bool, error) {
	decl, ok := rt.phpxMethod(obj.Class, "__call")
	if !ok {
		return nil, false, nil
	}
	defer rt.phpxQuietSuspend()()
	out, err := rt.invokeMethod(obj, decl, []any{method, phpxMagicArgs(args)}, scope)
	return out, true, err
}

// phpxMagicCallStatic answers `Class::name(...)` through __callStatic when the
// class declares no such method.
func (rt *Runtime) phpxMagicCallStatic(class *model.Class, called, method string, args []any, scope *Scope) (any, bool, error) {
	decl, ok := rt.phpxMethod(class, "__callStatic")
	if !ok {
		return nil, false, nil
	}
	defer rt.phpxQuietSuspend()()
	out, err := rt.invokeStatic(class, called, decl, []any{method, phpxMagicArgs(args)}, scope)
	return out, true, err
}

// phpxMagicArgValue answers the value a magic call's $arguments element holds.
// A variable argument reaches the call as the holder a by-reference parameter
// would make a cell from; the magic method takes it by value, so the array
// holds the value php's holds and not the holder.
func phpxMagicArgValue(a any) any {
	if ra, ok := a.(*model.RefArg); ok {
		return ra.Value
	}
	return a
}

// phpxMagicArgs is the $arguments array a magic call receives. php keeps the
// name of a named argument as the element's key, so a spread of a string-keyed
// array arrives as an array with those keys and not as a list of arguments;
// the name never reaches the script as a value.
func phpxMagicArgs(args []any) *model.Array {
	list := model.NewArraySize(len(args))
	for _, a := range args {
		if na, ok := a.(expr.NamedArg); ok {
			list.Set(na.Name, phpxMagicArgValue(na.Val))
			continue
		}
		list.Append(phpxMagicArgValue(a))
	}
	return list
}
