//go:build phpx

package runner

import (
	"github.com/titpetric/phpx/model"
)

// phpxGuard is one (object, name) a magic accessor is running for. php lets a
// __get that reads its own property see the plain property, not itself again.
type phpxGuard struct {
	obj  *model.Object
	name string
	kind string
}

// phpxMagicGet answers `$obj->name` through __get when the property is not
// there to read, or is not reachable from where the script stands. In the
// quiet mode isset() and empty() set, __isset decides first and a class
// without one answers nothing.
func (rt *Runtime) phpxMagicGet(obj *model.Object, name string, hidden bool, scope *Scope) (any, bool, error) {
	if obj.Class == nil {
		return nil, false, nil
	}
	if _, present := obj.Props[name]; present && !hidden {
		return nil, false, nil
	}
	if host, ok := phpxHostValue(obj); ok {
		if v, found := phpxHostField(host, name); found {
			return v, true, nil
		}
	}
	get, hasGet := rt.phpxMethod(obj.Class, "__get")
	if rt.phpxGuarded(obj, name, "get") {
		return nil, false, nil
	}
	if rt.phpxQuiet > 0 {
		final := rt.phpxQuietFinal
		empty := rt.phpxQuietEmpty
		isset, has := rt.phpxMethod(obj.Class, "__isset")
		if !has {
			// isset($obj->p) and empty($obj->p) answer without __get when
			// there is no __isset; a read the expression continues from,
			// isset($obj->p['k']), still needs the value.
			if final || empty || !hasGet {
				return nil, hasGet, nil
			}
		} else {
			defer rt.phpxGuard(obj, name, "get")()
			defer rt.phpxQuietSuspend()()
			set, err := rt.invokeMethod(obj, isset, []any{name}, scope)
			if err != nil || !phpTruthy(set) {
				return nil, true, err
			}
			if empty {
				if !hasGet {
					return nil, true, nil
				}
				// empty() asks for the value after __isset answers true.
			} else if !hasGet || final {
				rt.phpxQuietFinal = false
				return true, true, nil
			}
		}
	}
	if !hasGet {
		return nil, false, nil
	}
	defer rt.phpxGuard(obj, name, "get")()
	defer rt.phpxQuietSuspend()()
	v, err := rt.invokeMethod(obj, get, []any{name}, scope)
	return v, true, err
}

// helperGetFinal reads the property an isset() argument ends on. php answers
// that read from __isset alone, so it is final even inside a quiet chain whose
// earlier reads needed their values.
func (rt *Runtime) helperGetFinal(ref *scopeRef) func(base any, name string) any {
	get := rt.helperGet(ref)
	return func(base any, name string) any {
		quiet, final := rt.phpxQuiet, rt.phpxQuietFinal
		rt.phpxQuietFinal = true
		defer func() { rt.phpxQuiet, rt.phpxQuietFinal = quiet, final }()
		return get(base, name)
	}
}

// phpxReadProp reads a property the way php evaluates the left side of a
// compound assignment: the get hook, a visible stored property, or __get when
// the property is absent or hidden. A plain assignment stores without reading,
// so it never calls this.
func (rt *Runtime) phpxReadProp(obj *model.Object, name string, scope *Scope) (any, error) {
	if obj.Class == nil {
		return model.CellValue(obj.Props[name]), nil
	}
	if v, handled, err := rt.phpxHookGet(obj, name, scope); handled {
		return v, err
	}
	if v, ok := obj.Prop(rt.phpxSlotKey(obj, name, scope)); ok {
		hidden, err := rt.phpxPropVerdict(obj, name, scope)
		if err != nil {
			if got, handled, merr := rt.phpxMagicGet(obj, name, true, scope); handled {
				return got, merr
			}
			return nil, err
		}
		if hidden {
			if got, handled, merr := rt.phpxMagicGet(obj, name, true, scope); handled {
				return got, merr
			}
			return nil, nil
		}
		return v, nil
	}
	if got, handled, merr := rt.phpxMagicGet(obj, name, false, scope); handled {
		return got, merr
	}
	if err := rt.phpxUninitializedRead(obj, name, scope); err != nil {
		return nil, err
	}
	return nil, nil
}

// phpxMagicSet routes a write of a property that is not there through __set.
func (rt *Runtime) phpxMagicSet(obj *model.Object, name string, val any, scope *Scope) (bool, error) {
	if obj.Class == nil {
		return false, nil
	}
	if _, present := obj.Props[name]; present {
		return false, nil
	}
	if host, ok := phpxHostValue(obj); ok && phpxHostFieldSet(host, name, val) {
		return true, nil
	}
	set, ok := rt.phpxMethod(obj.Class, "__set")
	if !ok || rt.phpxGuarded(obj, name, "set") {
		return false, nil
	}
	defer rt.phpxGuard(obj, name, "set")()
	defer rt.phpxQuietSuspend()()
	_, err := rt.invokeMethod(obj, set, []any{name, val}, scope)
	return true, err
}

// phpxMagicUnset routes unset($obj->name) of a missing property through __unset.
func (rt *Runtime) phpxMagicUnset(obj *model.Object, name string, scope *Scope) (bool, error) {
	if obj.Class == nil {
		return false, nil
	}
	if _, present := obj.Props[name]; present {
		return false, nil
	}
	unset, ok := rt.phpxMethod(obj.Class, "__unset")
	if !ok || rt.phpxGuarded(obj, name, "unset") {
		return false, nil
	}
	defer rt.phpxGuard(obj, name, "unset")()
	defer rt.phpxQuietSuspend()()
	_, err := rt.invokeMethod(obj, unset, []any{name}, scope)
	return true, err
}

func (rt *Runtime) phpxGuarded(obj *model.Object, name, kind string) bool {
	for _, g := range rt.phpxGuards {
		if g.obj == obj && g.name == name && g.kind == kind {
			return true
		}
	}
	return false
}

// phpxGuard marks (obj, name, kind) as running and answers the func that clears it.
func (rt *Runtime) phpxGuard(obj *model.Object, name, kind string) func() {
	rt.phpxGuards = append(rt.phpxGuards, phpxGuard{obj, name, kind})
	n := len(rt.phpxGuards)
	return func() { rt.phpxGuards = rt.phpxGuards[:n-1] }
}

// phpxQuietSuspend clears the quiet mode while a magic accessor or a called
// body runs user code. php's isset() and empty() govern the reads written in
// their argument alone: a __get, __set or __isset body, a function or method
// the argument calls, and anything they call, read a property the ordinary
// way. The returned func restores the caller's flag.
func (rt *Runtime) phpxQuietSuspend() func() {
	quiet, final, empty := rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty
	rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty = 0, false, false
	return func() {
		rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty = quiet, final, empty
	}
}

// phpxQuietMark saves the quiet state while an operand php reads the ordinary
// way evaluates, such as an index key inside an isset() argument.
type phpxQuietMark struct {
	quiet int
	final bool
	empty bool
}

// phpxQuietEnter and phpxQuietLeave bracket the evaluation of an isset() or
// empty() argument.
func (rt *Runtime) phpxQuietEnter(final bool) {
	rt.phpxQuiet++
	rt.phpxQuietFinal = final
}
func (rt *Runtime) phpxQuietLeave() {
	if rt.phpxQuiet > 0 {
		rt.phpxQuiet--
	}
	rt.phpxQuietFinal = false
	rt.phpxQuietEmpty = false
}

// helperGetEmpty reads the property an empty() argument ends on. Without
// __isset php never calls __get; with it, the value is what empty() tests.
func (rt *Runtime) helperGetEmpty(ref *scopeRef) func(base any, name string) any {
	get := rt.helperGet(ref)
	return func(base any, name string) any {
		quiet, final, empty := rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty
		rt.phpxQuietEmpty = true
		defer func() { rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty = quiet, final, empty }()
		return get(base, name)
	}
}

// phpxInQuiet reports whether the expression being evaluated is the argument of
// isset() or empty().
func (rt *Runtime) phpxInQuiet() bool { return rt.phpxQuiet > 0 }
