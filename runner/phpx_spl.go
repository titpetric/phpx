//go:build phpx

package runner

import (
	"fmt"
	"github.com/titpetric/phpx/parser"
	"reflect"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// phpxMethod finds a method of obj's class by its php name, which is case
// insensitive.
func phpxMethod(obj *model.Object, name string) (*model.FuncDecl, bool) {
	if obj == nil || obj.Class == nil {
		return nil, false
	}
	if m, ok := obj.Class.Methods[name]; ok {
		return m, true
	}
	for key, m := range obj.Class.Methods {
		if strings.EqualFold(key, name) {
			return m, true
		}
	}
	return nil, false
}

// PhpxCallMethod calls a method of a script object whatever its visibility. It
// reports false when the class declares none by that name.
func (rt *Runtime) PhpxCallMethod(obj *model.Object, name string, args ...any) (any, bool, error) {
	decl, ok := phpxMethod(obj, name)
	if !ok {
		return nil, false, nil
	}
	v, err := rt.invokeMethod(obj, decl, args, rt.newScope())
	return v, true, err
}

// phpxInstallSPL adds the helper compiled expressions read an ArrayAccess
// object through: __phpx_offset(op, object, key[, value]).
func (rt *Runtime) phpxInstallSPL(env map[string]any) {
	env["__phpx_offset"] = adapt(func(op string, obj *model.Object, rest ...any) (any, error) {
		return rt.phpxOffset(op, obj, rest...)
	})
	env["__phpx_quiet"] = adapt(func(on, final bool) any {
		if on {
			rt.phpxQuietEnter(final)
		} else {
			rt.phpxQuietLeave()
		}
		return nil
	})
	// The hold/drop pair clears the flag for one operand php reads the
	// ordinary way, an index key, and restores the caller's state after it.
	env["__phpx_quiet_hold"] = adapt(func() any {
		saved := phpxQuietMark{quiet: rt.phpxQuiet, final: rt.phpxQuietFinal, empty: rt.phpxQuietEmpty}
		rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty = 0, false, false
		return saved
	})
	env["__phpx_quiet_drop"] = adapt(func(saved any) any {
		if mark, ok := saved.(phpxQuietMark); ok {
			rt.phpxQuiet, rt.phpxQuietFinal, rt.phpxQuietEmpty = mark.quiet, mark.final, mark.empty
		}
		return nil
	})
}

// phpxOffset runs one ArrayAccess operation: get, exists, set, unset.
func (rt *Runtime) phpxOffset(op string, obj *model.Object, rest ...any) (any, error) {
	method := map[string]string{"get": "offsetGet", "exists": "offsetExists", "set": "offsetSet", "unset": "offsetUnset"}[op]
	var key any
	if len(rest) > 0 {
		key = rest[0]
	}
	args := []any{key}
	if op == "set" && len(rest) > 1 {
		args = append(args, rest[1])
	}
	v, ok, err := rt.PhpxCallMethod(obj, method, args...)
	if !ok {
		return nil, fmt.Errorf("Cannot use object of type %s as array", obj.Class.Name)
	}
	return v, err
}

// phpxArrayAccessSet writes `$object[$k] = v`, `$object[] = v` and the compound
// forms, taking the key the caller evaluated once. It reports false when base
// is not a script object with offsetSet.
func (rt *Runtime) phpxArrayAccessSet(base any, op string, key any, rhs any) (bool, error) {
	obj, ok := base.(*model.Object)
	if !ok {
		return false, nil
	}
	if _, has := phpxMethod(obj, "offsetSet"); !has {
		return false, nil
	}
	if op != "=" && op != "" && op != "[]=" {
		cur, err := rt.phpxOffset("get", obj, key)
		if err != nil {
			return true, err
		}
		if rhs, err = rt.applyAssignOp(op, cur, rhs); err != nil {
			return true, err
		}
	}
	_, err := rt.phpxOffset("set", obj, key, rhs)
	return true, err
}

// phpxArrayAccessGet reads `$object[$k]` through offsetGet when base is a
// script object with the method. It reports false for any other base, so the
// caller falls back to the array-shaped storage.
func (rt *Runtime) phpxArrayAccessGet(base, key any) (any, bool, error) {
	obj, ok := base.(*model.Object)
	if !ok {
		return nil, false, nil
	}
	if _, has := phpxMethod(obj, "offsetGet"); !has {
		return nil, false, nil
	}
	v, _, err := rt.PhpxCallMethod(obj, "offsetGet", key)
	return v, true, err
}

// phpxArrayAccessElementWrite performs a write that reaches through an index of
// an ArrayAccess object: `$object[$k]['x'] = $v`, `$object[$k][] = $v` and the
// compound forms. php reads the element through offsetGet, writes into it and
// stores it back through offsetSet when the method returns by reference, which
// is what an internal class does; the prelude marks their offsetGet that way.
// It reports false when the base chain does not bottom out at such an object,
// or the element is not an array, so the ordinary container path runs.
func (rt *Runtime) phpxArrayAccessElementWrite(tgt *model.Index, op string, value model.Expr, scope *Scope) (bool, any, error) {
	var levels []*model.Index
	base := modelutil.UnwrapParenthesized(tgt.Base)
	for {
		idx, ok := base.(*model.Index)
		if !ok {
			break
		}
		levels = append(levels, idx)
		base = modelutil.UnwrapParenthesized(idx.Base)
	}
	if len(levels) == 0 {
		return false, nil, nil
	}
	bottom := levels[len(levels)-1]
	holder, err := rt.container(bottom.Base, scope)
	if err != nil {
		return true, nil, err
	}
	obj, ok := holder.(*model.Object)
	if !ok {
		return false, nil, nil
	}
	decl, has := phpxMethod(obj, "offsetGet")
	if !has || !decl.ByRef {
		return false, nil, nil
	}
	key, err := rt.Eval(bottom.Index, scope)
	if err != nil {
		return true, nil, err
	}
	element, hasGet, err := rt.phpxArrayAccessGet(holder, key)
	if err != nil {
		return true, nil, err
	}
	if !hasGet {
		return false, nil, nil
	}
	// An element offsetGet answers null cannot be modified in place: php warns
	// and drops the write, so the element stays as it was. A non-array element
	// is another store (an object the write reaches into) and the ordinary
	// container path handles it.
	if element == nil {
		_, err := rt.Eval(value, scope)
		return true, nil, err
	}
	if _, isArray := element.(*model.Array); !isArray {
		return false, nil, nil
	}
	keys := make([]any, 0, len(levels)-1)
	for i := len(levels) - 2; i >= 0; i-- {
		k, err := rt.Eval(levels[i].Index, scope)
		if err != nil {
			return true, nil, err
		}
		keys = append(keys, k)
	}
	var leaf any
	if op != "[]=" && tgt.Index != nil {
		if leaf, err = rt.Eval(tgt.Index, scope); err != nil {
			return true, nil, err
		}
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return true, nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	updated, result, err := rt.phpxAssignInto(element, keys, leaf, op, rhs)
	if err != nil {
		return true, nil, err
	}
	if updated == nil {
		return true, nil, nil
	}
	_, err = rt.phpxOffset("set", obj, key, updated)
	return true, result, err
}

// phpxAssignInto writes rhs at leaf inside element, through the keys between the
// ArrayAccess index and the leaf. An intermediate array splits before the write,
// so a copy taken before it keeps the old values, and a missing one is created.
func (rt *Runtime) phpxAssignInto(element any, keys []any, leaf any, op string, rhs any) (any, any, error) {
	top := element
	cur := element
	for _, k := range keys {
		arr, ok := cur.(*model.Array)
		if !ok {
			return nil, nil, nil
		}
		arr.Split()
		next := helperIndex(arr, k)
		if next == nil {
			next = model.NewArray()
			arr.Set(normalizeKey(k), next)
		}
		cur = next
	}
	arr, ok := cur.(*model.Array)
	if !ok {
		return nil, nil, nil
	}
	arr.Split()
	if op == "[]=" || leaf == nil {
		arr.Append(rhs)
		return top, rhs, nil
	}
	k := normalizeKey(leaf)
	old, _ := arr.Get(k)
	next, err := rt.applyAssignOp(op, old, rhs)
	if err != nil {
		return nil, nil, err
	}
	arr.Set(k, next)
	return top, next, nil
}

// phpxArrayAccessUnset runs offsetUnset for `unset($object[$k])`.
func (rt *Runtime) phpxArrayAccessUnset(base, key any) bool {
	obj, ok := base.(*model.Object)
	if !ok {
		return false
	}
	if _, has := phpxMethod(obj, "offsetUnset"); !has {
		return false
	}
	_, _ = rt.phpxOffset("unset", obj, key)
	return true
}

// PhpxIterate walks a Traversable script object: an IteratorAggregate is
// resolved through getIterator() until an Iterator is reached, and an Iterator
// is driven through rewind, valid, current, key and next. It reports false for
// an object that is neither, which a foreach then reads as its properties.
func (rt *Runtime) PhpxIterate(obj *model.Object, yield func(key, value any) bool) (bool, error) {
	for depth := 0; depth < 16; depth++ {
		if _, ok := phpxMethod(obj, "getIterator"); ok {
			next, _, err := rt.PhpxCallMethod(obj, "getIterator")
			if err != nil {
				return true, err
			}
			switch it := next.(type) {
			case *model.Object:
				obj = it
				continue
			case *model.Array:
				it.Range(yield)
				return true, nil
			case PhpxHostIterator:
				return true, phpxForeachHost(it, yield)
			}
			return true, fmt.Errorf("getIterator() must return a Traversable")
		}
		break
	}
	for _, m := range []string{"rewind", "valid", "current", "key", "next"} {
		if _, ok := phpxMethod(obj, m); !ok {
			return false, nil
		}
	}
	if _, _, err := rt.PhpxCallMethod(obj, "rewind"); err != nil {
		return true, err
	}
	for {
		valid, _, err := rt.PhpxCallMethod(obj, "valid")
		if err != nil {
			return true, err
		}
		if !phpTruthy(valid) {
			return true, nil
		}
		value, _, err := rt.PhpxCallMethod(obj, "current")
		if err != nil {
			return true, err
		}
		key, _, err := rt.PhpxCallMethod(obj, "key")
		if err != nil {
			return true, err
		}
		if !yield(key, value) {
			return true, nil
		}
		if _, _, err := rt.PhpxCallMethod(obj, "next"); err != nil {
			return true, err
		}
	}
}

// phpxForeachObject drives a foreach over a Traversable object.
func (rt *Runtime) phpxForeachObject(obj *model.Object, iter func(k, v any) bool) (bool, error) {
	return rt.PhpxIterate(obj, iter)
}

// PhpxThrowValue is the error `throw $value` raises: a built-in throwable as
// itself, an instance of a declared class wrapped with its class.
func PhpxThrowValue(v any) error {
	if err, ok := v.(error); ok {
		return err
	}
	if obj, ok := v.(*model.Object); ok {
		return newObjectError(obj)
	}
	return fmt.Errorf("uncaught exception: %s", phpString(v))
}

// PhpxClone is php's `clone`: a new object of the same class holding a copy of
// every property, arrays by value and objects by handle, and then __clone() is
// called on the copy.
func (rt *Runtime) PhpxClone(v any) (any, error) {
	obj, ok := v.(*model.Object)
	if !ok {
		// A value a binding returned (DateTime, DateInterval) is a pointer to a
		// struct; the copy is a new struct holding the same fields.
		if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && !rv.IsNil() && rv.Elem().Kind() == reflect.Struct {
			dup := reflect.New(rv.Elem().Type())
			dup.Elem().Set(rv.Elem())
			return dup.Interface(), nil
		}
		return nil, fmt.Errorf("__clone method called on non-object")
	}
	dup := model.NewObject(obj.Class)
	obj.Range(func(name string, val any) bool {
		dup.SetProp(name, phpxCloneValue(val))
		return true
	})
	// The Go value behind an object that extends a host class is copied too.
	if host, ok := phpxHostValue(obj); ok {
		if rv := reflect.ValueOf(host); rv.Kind() == reflect.Pointer && !rv.IsNil() && rv.Elem().Kind() == reflect.Struct {
			cp := reflect.New(rv.Elem().Type())
			cp.Elem().Set(rv.Elem())
			dup.PhpxHost = cp.Interface()
		}
	}
	if _, _, err := rt.PhpxCallMethod(dup, "__clone"); err != nil {
		return nil, err
	}
	// A clone is its own instance and php destroys it on its own last
	// reference; see phpx_destruct.go.
	rt.phpxTrackInstance(dup)
	return dup, nil
}

// phpxCloneValue copies a property for `clone`: an array becomes an array of
// its own, recursively, and a reference element becomes the value it holds.
// php copies the array and keeps a live reference, but the runtime has no
// refcount to tell a live one from one whose last variable went out of scope,
// so the copy takes the value. An object stays a handle, as php copies it.
func phpxCloneValue(v any) any {
	switch t := v.(type) {
	case *model.Cell:
		return phpxCloneValue(t.V)
	case *model.Array:
		out := model.NewArraySize(t.Len())
		t.Range(func(k, val any) bool {
			out.Set(k, phpxCloneValue(val))
			return true
		})
		return out
	}
	return v
}

// PhpxStaticCall calls a static method by class and name whatever its
// visibility, with the called class set to class.
func (rt *Runtime) PhpxStaticCall(class, method string, args ...any) (any, bool, error) {
	c, ok := rt.lookupClass(strings.TrimPrefix(class, "\\"))
	if !ok {
		return nil, false, nil
	}
	for name, decl := range c.Methods {
		if strings.EqualFold(name, method) {
			obj := model.NewObject(c)
			v, err := rt.invokeMethod(obj, decl, args, rt.newScope())
			return v, true, err
		}
	}
	return nil, false, nil
}

// PhpxPublicProps visits the public properties of obj in their order, which is
// what json_encode, get_object_vars from outside and a foreach from outside see.
func (rt *Runtime) PhpxPublicProps(obj *model.Object, yield func(name string, v any) bool) {
	info, _ := phpxHiddenProps.Load(obj.Class)
	table, _ := info.(map[string]phpxPropInfo)
	obj.Range(func(name string, v any) bool {
		if phpxIsShadowKey(name) {
			return true
		}
		if p, hidden := table[name]; hidden && p.visibility != "" && p.visibility != "public" {
			return true
		}
		return yield(name, v)
	})
}

// PhpxFrameMark is the depth of the frame stack.
func (rt *Runtime) PhpxFrameMark() int { return len(rt.frames) }

// PhpxFrameDetach takes the frames above mark off the stack and returns them,
// which is what a generator does when it yields. Each one is marked detached: a
// returning frame checks the mark, so an abandoned generator unwinds without
// popping a frame the runtime still has.
func (rt *Runtime) PhpxFrameDetach(mark int) []*Scope {
	if mark > len(rt.frames) {
		return nil
	}
	saved := append([]*Scope(nil), rt.frames[mark:]...)
	for _, s := range saved {
		s.phpxDetached = true
	}
	rt.frames = rt.frames[:mark]
	return saved
}

// PhpxFrameAttach puts detached frames back on top, as a generator does on resume.
func (rt *Runtime) PhpxFrameAttach(saved []*Scope) {
	for _, s := range saved {
		s.phpxDetached = false
	}
	rt.frames = append(rt.frames, saved...)
}

// PhpxEval runs php source as eval() does: declarations are hoisted, the
// statements run in a scope of their own, and a return gives the value. A parse
// error is a ParseError the script can catch. The code's file is php's
// "<caller>(<line>) : eval()'d code", which is what __FILE__ and a
// ReflectionClass of a class it declares report.
func (rt *Runtime) PhpxEval(code string) (any, error) {
	file := "eval()'d code"
	if caller := rt.currentSourceFile(); caller != "" {
		if line := rt.currentSourceLine(); line > 0 {
			file = fmt.Sprintf("%s(%d) : eval()'d code", caller, line)
		}
	}
	source := "<?php " + code
	if rt.evalMeta == nil {
		rt.evalMeta = make(map[string]any, 4)
	}
	if meta, ok := rt.evalMeta[file].(*phpxSourceMeta); ok {
		meta.merge(phpxScanSource(source))
	} else {
		rt.evalMeta[file] = phpxScanSource(source)
	}
	prog, err := parser.ParseFile(file, source)
	if err != nil {
		return nil, &phpxParseError{msg: err.Error()}
	}
	if err := rt.hoist(prog, file); err != nil {
		return nil, err
	}
	// php evaluates the code in the caller's variable scope, so a variable it
	// assigns is the caller's and a read sees the caller's values.
	value, _, runErr := rt.exec(prog.Stmts, rt.CurrentScope())
	return value, runErr
}

// phpxParseError is the ParseError an eval of bad source raises.
type phpxParseError struct{ msg string }

func (e *phpxParseError) Error() string          { return e.msg }
func (e *phpxParseError) ThrowableClass() string { return "ParseError" }

// PhpxBacktrace is debug_backtrace(): one entry per running frame, the nearest
// first, each with the function it runs, its call site and the object and
// class of a method. php reports the file and line a frame was called from,
// so every entry takes its own call site.
func (rt *Runtime) PhpxBacktrace(withObjects bool, limit int) *model.Array {
	out := model.NewArray()
	entry := func(scope *Scope, file string, line int) *model.Array {
		e := model.NewArray()
		e.Set("function", scope.fn)
		if file != "" {
			e.Set("file", file)
		}
		if line > 0 {
			e.Set("line", int64(line))
		}
		if class, ok := scope.Get("__class__"); ok {
			e.Set("class", class)
		}
		if this, ok := scope.Get("this"); ok && this != nil {
			if withObjects {
				e.Set("object", this)
			}
			e.Set("type", "->")
		} else if _, ok := scope.Get("__class__"); ok {
			e.Set("type", "::")
		}
		return e
	}
	for i := len(rt.frames) - 1; i > 0; i-- {
		if limit > 0 && out.Len() >= limit {
			break
		}
		scope := rt.frames[i]
		file := scope.callFile
		if file == "" {
			file = rt.entrypoint
		}
		out.Append(entry(scope, file, scope.callLine))
	}
	return out
}

// phpxListPart reads element i of `[$a, $b] = $object` through offsetGet when
// the object implements ArrayAccess, and answers null for any other object as
// php does for a value that is no array.
func (rt *Runtime) phpxListPart(obj *model.Object, i int64) any {
	v, ok, err := rt.PhpxCallMethod(obj, "offsetGet", i)
	if !ok || err != nil {
		return nil
	}
	return v
}

// phpxCoalesceElement answers `$object[$k] ??= $v` for an ArrayAccess object, reporting false otherwise.
func (rt *Runtime) phpxCoalesceElement(base, key any, value model.Expr, scope *Scope) (any, bool, error) {
	obj, ok := base.(*model.Object)
	if !ok {
		return nil, false, nil
	}
	if _, has := phpxMethod(obj, "offsetExists"); !has {
		return nil, false, nil
	}
	exists, err := rt.phpxOffset("exists", obj, key)
	if err != nil {
		return nil, true, err
	}
	if exists != nil && exists != false {
		cur, err := rt.phpxOffset("get", obj, key)
		if err != nil {
			return nil, true, err
		}
		if cur != nil {
			return cur, true, nil
		}
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, true, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	_, err = rt.phpxOffset("set", obj, key, rhs)
	return rhs, true, err
}
