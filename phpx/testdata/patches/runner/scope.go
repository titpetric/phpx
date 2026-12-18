package runner

import (
	"context"

	"github.com/titpetric/phpx/model"
)

type scopeContextKey struct{}

type envContextKey struct{}

// Scope is a flat variable table for one execution frame.
//
// PHP has no block scoping: the enclosing function scope holds variables
// introduced inside if/for/foreach bodies. Each function call gets a fresh
// Scope; the file body runs in the global Scope.
//
// The `global` keyword binds a name here to the global frame's table; see
// runner/phpx.go. Upstream phpscript implements no such keyword, and the
// untagged build of this tree answers as upstream does.
type Scope struct {
	vars     map[string]any
	deferred []any

	// args holds the current call's positional arguments for
	// func_get_args(). A typed field, not a vars entry: storing the
	// slice beneath a hidden name boxed it into an interface on every call.
	// The map write adds a second cost on the same hot path.
	args []any

	// statics maps a name declared by a `static $x` statement in this frame to
	// the persistent bag holding it (see Runtime.funcStatics). Reads and
	// writes of a bound name resolve through the bag. A later `$x = ...` in
	// the function persists across calls. The map is nil in a frame that
	// declares no statics, and the common path pays one nil check.
	statics map[string]map[string]any

	// refs binds a name to a cell it shares with another name: a reference.
	refs map[string]*model.Cell

	// phpxHolds names the variables a write over could release: one holding an
	// instance with a `__destruct`, or a container that may. It is empty in a
	// frame that holds none, and a short slice rather than a map because the
	// common frame holds none at all and a frame that holds one scans a name
	// or two. See phpx_destruct.go.
	phpxHolds []string

	// fn is what debug_backtrace() names this frame: the function or method the
	// frame runs, `{closure}` for a closure, and empty for the file body. Laravel
	// guesses a relation's foreign key from the caller's name, so a frame that
	// answered nothing turned `url()` into `_id`.
	fn string

	// file is the __FILE__ this frame runs, kept as a field so a callee's
	// call site costs a field read and not a map lookup.
	file string

	// callFile and callLine are where this frame was called from: the caller's
	// file and the line of the call. debug_backtrace() reports a file and a
	// line for every frame, and Pest stops on a trace that has neither.
	callFile string
	callLine int

	// phpxFrameID names this use of the frame. The destructor's witness
	// stores it beside a scope and a local, so a value a returning frame left
	// behind is not taken as reachable from the next call that reuses the
	// scope. Zero is a frame that is not on the stack.
	phpxFrameID uint64

	// phpxDetached marks a frame a generator took off the runtime's stack when
	// its body yielded. The frame is not where the deferred pop expects it, so
	// an abandoned generator's unwind leaves the stack alone.
	phpxDetached bool
}

// NewScope returns an empty scope.
func NewScope() *Scope {
	return &Scope{vars: map[string]any{}}
}

// bindStatic links name to its persistent storage for the rest of this frame.
func (s *Scope) bindStatic(name string, bag map[string]any) {
	if s.statics == nil {
		s.statics = map[string]map[string]any{}
	}
	s.statics[name] = bag
}

// Get returns the value of name and whether the scope holds it.
func (s *Scope) Get(name string) (any, bool) {
	if s.refs != nil {
		if cell, ok := s.refs[name]; ok {
			return cell.V, true
		}
	}
	if s.statics != nil {
		if bag, ok := s.statics[name]; ok {
			v, ok := bag[name]
			return v, ok
		}
	}
	v, ok := s.vars[name]
	return v, ok
}

// Set stores name=val.
func (s *Scope) Set(name string, val any) {
	if s.refs != nil {
		if cell, ok := s.refs[name]; ok {
			cell.Set(val)
			return
		}
	}
	if s.statics != nil {
		if bag, ok := s.statics[name]; ok {
			bag[name] = val
			return
		}
	}
	s.vars[name] = val
}

// Unset removes name from the frame, keeping a static's value as PHP does.
func (s *Scope) Unset(name string) {
	delete(s.refs, name)
	delete(s.statics, name)
	delete(s.vars, name)
}

// Defer registers a callback the frame's return runs, last in first out.
func (s *Scope) Defer(callback any) {
	s.deferred = append(s.deferred, callback)
}

// DefinedVars returns a snapshot of PHP-visible variables in this frame.
// The magic constants and the class a method binds are interpreter
// bookkeeping: the snapshot drops those names and `this`, which the call binds
// and no body declares. A double-underscore prefix is not enough, because a
// script declares `$__env` and Laravel's compiled views read it back through
// get_defined_vars().
func (s *Scope) DefinedVars() map[string]any {
	vars := make(map[string]any, len(s.vars)+len(s.statics))
	for name, value := range s.vars {
		if name == "this" || scopeMagic(name) {
			continue
		}
		vars[name] = value
	}
	for name, bag := range s.statics {
		if value, ok := bag[name]; ok {
			vars[name] = value
		}
	}
	for name, cell := range s.refs {
		vars[name] = cell.V
	}
	return vars
}

// scopeMagic reports a slot the runtime fills for a magic constant, a method's
// class, or the statics a frame carries: `__static__` is the called class and
// `__statics__` the bag a `static $x` lives in. php holds none of them as a
// variable, and the two runtime slots are named so narrowly because a script
// declares `$__env` and Laravel's compiled views read it back through
// get_defined_vars().
func scopeMagic(name string) bool {
	switch name {
	case "__class__", "__parent__", "__FILE__", "__DIR__", "__static__", "__statics__":
		return true
	}
	return false
}

// contextWithScope returns a context holding one binding's frame, file and line.
func (rt *Runtime) contextWithScope(ctx context.Context, scope *Scope) context.Context {
	c := &bindingCtx{Context: ctx, scope: scope, env: rt.Env}
	rt.fillSource(scope, c)
	return c
}

// ScopeFromContext returns the active PHP execution frame attached to a
// context auto-injected into a registered free function.
func ScopeFromContext(ctx context.Context) (*Scope, bool) {
	scope, ok := ctx.Value(scopeContextKey{}).(*Scope)
	return scope, ok
}

// EnvFromContext returns the request-scoped environment attached to contexts
// auto-injected into registered Go callables.
func EnvFromContext(ctx context.Context) (map[string]string, bool) {
	env, ok := ctx.Value(envContextKey{}).(map[string]string)
	return env, ok
}
