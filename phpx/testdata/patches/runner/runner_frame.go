package runner

import (
	"errors"
	"strings"

	"github.com/titpetric/phpx/model"
)

// This file runs a PHP callee in its own frame: a named function, a
// method with $this bound, a closure over its captured environment, with the
// parameter binding they share and the deferred and shutdown callbacks that
// unwind a frame and a program.

// phpxFrameHeld is the instance a constructor built, which `new` has not handed on yet.
func phpxFrameHeld(decl *model.FuncDecl, ret, obj any) any {
	if ret == nil && obj != nil && strings.EqualFold(decl.Name, "__construct") {
		return obj
	}
	return ret
}

// invokeFunc runs a user-defined function in a fresh scope.
func (rt *Runtime) invokeFunc(decl *model.FuncDecl, args []any) (ret any, err error) {
	// A function an isset() or empty() argument calls reads properties the
	// ordinary way; php's quiet covers the argument's own reads alone.
	defer rt.phpxQuietSuspend()()
	scope := rt.acquireScope()
	defer rt.releaseScope(scope)
	scope.fn = decl.Name
	rt.pushFrame(scope)
	defer func() { rt.popFrameHolding(scope, ret) }()
	if decl.Filename != "" {
		rt.setScopeFile(scope, decl.Filename)
	}
	scope.args = args
	if err := rt.bindParams(decl, args, scope); err != nil {
		return nil, err
	}
	val, _, runErr := rt.exec(decl.Body, scope)
	return val, combineErrors(runErr, rt.runDeferred(scope, 0))
}

// invokeMethod runs a method with $this bound to obj in a fresh scope.
func (rt *Runtime) invokeMethod(obj *model.Object, decl *model.FuncDecl, args []any, caller *Scope) (ret any, err error) {
	return rt.invokeMethodFrom(obj, nil, decl, args, caller)
}

// invokeMethodFrom runs a method whose declaration was resolved on the class
// `from`, which `parent::f()` and an ancestor's `Class::f()` name. The body
// runs on obj, but `self::` and `parent::` resolve from `from`: a trait folded
// into a class and into its parent gives each composition its own context, so
// the parent's copy does not resolve `parent::` back to itself.
func (rt *Runtime) invokeMethodFrom(obj *model.Object, from *model.Class, decl *model.FuncDecl, args []any, caller *Scope) (ret any, err error) {
	// A method an isset() or empty() argument calls reads properties the
	// ordinary way; php's quiet covers the argument's own reads alone.
	defer rt.phpxQuietSuspend()()
	scope := rt.acquireScope()
	defer rt.releaseScope(scope)
	scope.fn = decl.Name
	rt.pushFrame(scope)
	defer func() { rt.popFrameHolding(scope, phpxFrameHeld(decl, ret, obj)) }()
	if decl.Filename != "" {
		rt.setScopeFile(scope, decl.Filename)
	}
	scope.Set("this", obj)
	scope.args = args
	// A method the class left to a child has no body to run. The fork refuses
	// the call where an untagged build runs an empty body.
	if err := rt.phpxCallAbstract(obj.Class, decl); err != nil {
		return nil, err
	}
	if obj.Class != nil {
		// The class of the running body, not of the instance: `self::` in a
		// method inherited from a parent resolves to the parent. Its parent is
		// what `parent::` reads, and the fork's frame records both.
		context := obj.Class
		if from != nil {
			context = from
		}
		owner := rt.phpxOwnerClass(context, decl)
		scope.Set("__class__", rt.boxed(owner))
		rt.phpxSetCalled(scope, obj.Class.Name)
		if parent := rt.phpxParentScope(owner); parent != "" {
			scope.Set("__parent__", rt.boxed(parent))
		}
	}
	// The span name costs two string builds and they happen only when an
	// observer is listening.
	if len(rt.observers) > 0 {
		name := obj.ID
		if name == "" && obj.Class != nil {
			name = obj.Class.Name
		}
		if name != "" {
			name += "."
		}
		traceScope := caller
		if traceScope == nil {
			traceScope = scope
		}
		defer rt.trace(traceScope, name+decl.Name)()
	}
	if err := rt.bindParams(decl, args, scope); err != nil {
		return nil, err
	}
	val, _, runErr := rt.exec(decl.Body, scope)
	return val, combineErrors(runErr, rt.runDeferred(scope, 0))
}

// closureEnv holds the values a closure captures from its defining scope.
type closureEnv struct {
	filename  any
	directory any
	captured  map[string]any
	this      any
	class     any
	// parent is the class `parent::` resolves to, carried so a closure
	// declared inside a method answers it as the method body does.
	parent any
	// called is the class `static::` resolves to, carried the same way.
	called string

	// statics holds this closure value's function-static bags: PHP keeps a
	// `static $x` storage per closure instance and two counters built by
	// the same factory count independently. Keyed like Runtime.funcStatics.
	statics map[*model.StaticVar]map[string]any

	// refs maps a `use (&$x)` name to the cell that holds it.
	refs map[string]*model.Cell
}

// captureClosureEnv snapshots scope for a closure declared in it.
func captureClosureEnv(cl *model.Closure, scope *Scope) closureEnv {
	env := closureEnv{statics: map[*model.StaticVar]map[string]any{}}
	env.filename, _ = scope.Get("__FILE__")
	env.directory, _ = scope.Get("__DIR__")
	if !cl.Static {
		env.this, _ = scope.Get("this")
	}
	// A static closure has no $this and still sits in its class: self::, parent::
	// and static:: resolve there.
	env.class, _ = scope.Get("__class__")
	env.parent, _ = scope.Get("__parent__")
	env.called, _ = phpxCalled(scope)
	if len(cl.Uses) > 0 {
		env.captured = make(map[string]any, len(cl.Uses))
		for _, use := range cl.Uses {
			// A by-reference capture binds the same value a by-value one does:
			// the runtime has no reference cells and the distinction only shows
			// up in writes the closure makes back to the enclosing frame, which
			// it cannot do either way.
			value, _ := scope.Get(use.Name)
			env.captured[use.Name] = value
			env.refs = phpxCaptureRef(env.refs, use, scope)
		}
	}
	return env
}

// invokeClosure runs a closure in a fresh scope seeded with its captures.
func (rt *Runtime) invokeClosure(cl *model.Closure, args []any, env closureEnv) (ret any, err error) {
	// A closure an isset() or empty() argument calls reads properties the
	// ordinary way; php's quiet covers the argument's own reads alone.
	defer rt.phpxQuietSuspend()()
	scope := rt.newScope()
	scope.fn = "{closure}"
	rt.pushFrame(scope)
	defer func() { rt.popFrameHolding(scope, ret) }()
	scope.args = args
	if env.filename != nil {
		scope.Set("__FILE__", env.filename)
		scope.file, _ = env.filename.(string)
	}
	if env.directory != nil {
		scope.Set("__DIR__", env.directory)
	}
	if env.this != nil {
		scope.Set("this", env.this)
	}
	if env.class != nil {
		scope.Set("__class__", env.class)
	}
	if env.parent != nil {
		scope.Set("__parent__", env.parent)
	}
	rt.phpxSetCalled(scope, env.called)
	for name, value := range env.captured {
		scope.Set(name, value)
	}
	scope.Set(staticsKey, env.statics)
	defer rt.phpxSyncRefs(env, scope)()
	decl := &model.FuncDecl{Params: cl.Params, Body: cl.Body}
	if err := rt.bindParams(decl, args, scope); err != nil {
		return nil, err
	}
	val, _, runErr := rt.exec(cl.Body, scope)
	return val, combineErrors(runErr, rt.runDeferred(scope, 0))
}

// runDeferred invokes callbacks registered since mark in last-in, first-out order, each once.
func (rt *Runtime) runDeferred(scope *Scope, mark int) error {
	var errs []error
	for len(scope.deferred) > mark {
		i := len(scope.deferred) - 1
		callback := scope.deferred[i]
		scope.deferred[i] = nil
		scope.deferred = scope.deferred[:i]
		if _, err := rt.invokeWithScopeContext(callback, nil, scope); err != nil {
			errs = append(errs, err)
		}
	}
	return combineErrors(errs...)
}

func (rt *Runtime) runShutdown() error {
	if len(rt.shutdown) == 0 {
		return nil
	}
	defer rt.suspendDeadline()()

	var errs []error
	scope := rt.newScope()
	rt.pushFrame(scope)
	defer rt.popFrame(scope)
	for len(rt.shutdown) > 0 {
		callback := rt.shutdown[0]
		rt.shutdown[0] = nil
		rt.shutdown = rt.shutdown[1:]
		if _, err := rt.invokeWithScopeContext(callback, nil, scope); err != nil {
			errs = append(errs, err)
		}
	}
	return combineErrors(errs...)
}

// combineErrors returns a single error unchanged and joins more than one.
func combineErrors(errs ...error) error {
	nonNil := errs[:0]
	for _, err := range errs {
		if err != nil {
			nonNil = append(nonNil, err)
		}
	}
	switch len(nonNil) {
	case 0:
		return nil
	case 1:
		return nonNil[0]
	default:
		return errors.Join(nonNil...)
	}
}

// bindParams binds positional args to parameters, applying defaults and collecting a variadic tail.
func (rt *Runtime) bindParams(decl *model.FuncDecl, args []any, scope *Scope) error {
	args, err := rt.phpxNamedArgs(decl, args, scope)
	if err != nil {
		return err
	}
	for i, p := range decl.Params {
		if p.Variadic {
			// min, because a caller that stopped short of the variadic
			// parameter leaves i past the end: `f($a, $b, ...$rest)` called as
			// `f("x")` reaches here with i at 2 and one argument, and args[i:]
			// panics on the slice bound.
			tail := args[min(i, len(args)):]
			rest := model.NewArraySize(len(tail))
			for _, arg := range tail {
				argv, err := rt.phpxCheckParam(decl, p, i, phpxVariadicCheckArg(arg), scope)
				if err != nil {
					return err
				}
				phpxVariadicAppend(rest, phpxVariadicCheckedArg(arg, argv))
			}
			scope.Set(p.Name, rest)
			return nil
		}
		if i < len(args) {
			argv, err := rt.phpxCheckParam(decl, p, i, args[i], scope)
			if err != nil {
				return err
			}
			scope.Set(p.Name, phpxBindArray(decl, p.Name, argv))
			continue
		}
		if p.Default != nil {
			v, err := rt.Eval(p.Default, scope)
			if err != nil {
				return err
			}
			scope.Set(p.Name, v)
			continue
		}
		scope.Set(p.Name, nil)
	}
	return nil
}
