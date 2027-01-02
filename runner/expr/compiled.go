package expr

import (
	"fmt"
	"strconv"

	"github.com/titpetric/phpx/model"
)

// Compiled is a model.Expr compiled straight to a closure chain, with the
// bindings Eval fills before running: variables by slot, closure literals by
// slot, and the registered-function names to install into the base env. It
// holds no bytecode; the string round-trip via the transpiler and
// expr-lang's parser never happens for an expression compiled here.
type Compiled struct {
	Program  *Program
	Vars     []BoundVar
	Calls    []string
	Closures []BoundClosure
	// Exprs holds the marked sub-expressions (`++`/`--`, include) the
	// compiled closures run via the __eval base helper, keyed by
	// the mark id, the same contract the transpiler's marks use.
	Exprs map[string]model.Expr
}

// CompileExpr compiles a model.Expr directly to a closure chain. It covers
// the whole expression vocabulary the runtime evaluates; a shape outside
// the vocabulary is an error, spelled the way the transpiler spells one.
func CompileExpr(e model.Expr, h *Helpers) (*Compiled, error) {
	dc := &directCompiler{h: h, slots: map[string]int{}}
	body, err := dc.compile(e)
	if err != nil {
		return nil, err
	}
	if (len(dc.exprs) > 0 || dc.outParams) && len(dc.vars) > 0 {
		// A marked sub-expression or a by-reference output argument writes
		// the scope mid-evaluation. A slot snapshot taken before the run
		// would miss it: $w++ . $w must read the incremented $w, and the
		// right operand of `preg_match(..., $m) && isset($m[1])` must see
		// the matches the call wrote. Recompile with variables read live
		// via the __var helper.
		dc = &directCompiler{h: h, liveVars: true, slots: map[string]int{}}
		if body, err = dc.compile(e); err != nil {
			return nil, err
		}
	}
	prog := &Program{slots: dc.slots}
	prog.run = wrapRoot(h, body)
	return &Compiled{
		Program:  prog,
		Vars:     dc.vars,
		Calls:    dc.calls,
		Closures: dc.closures,
		Exprs:    dc.exprs,
	}, nil
}

type directCompiler struct {
	h        *Helpers
	liveVars bool
	// outParams records a compiled builtin with by-reference output arguments.
	// The setter writes the scope. A slot snapshot would hide that write from a
	// later operand of the same expression.
	outParams bool
	// quietTail marks the property read an isset() or empty() argument ends
	// on: 1 for isset(), which php answers from __isset alone, and 2 for
	// empty(), which asks __isset and then the value. The base chain compiles
	// with the mark cleared, because a read on the way needs its value.
	quietTail int
	slots     map[string]int
	vars      []BoundVar
	calls     []string
	callSeen  map[string]struct{}
	closures  []BoundClosure
	exprs     map[string]model.Expr
}

// markCall registers e as a marked sub-expression and compiles it to an __eval call on its id.
func (dc *directCompiler) markCall(e model.Expr) closure {
	if dc.exprs == nil {
		dc.exprs = map[string]model.Expr{}
	}
	id := "__m" + strconv.Itoa(len(dc.exprs))
	dc.exprs[id] = e
	return baseCall("__eval", []closure{constClosure(id)})
}

// bindVar returns a name's slot, registering the binding on first sight.
func (dc *directCompiler) bindVar(name string, isConst bool) int {
	ident := "v_" + name
	if isConst {
		ident = constIdentPrefix + name
	} else if name == "this" {
		ident = "this"
	}
	if slot, ok := dc.slots[ident]; ok {
		return slot
	}
	slot := len(dc.slots)
	dc.slots[ident] = slot
	dc.vars = append(dc.vars, BoundVar{Name: name, Const: isConst, Slot: slot})
	return slot
}

const constIdentPrefix = "c_"

func (dc *directCompiler) addCall(name string) {
	if _, ok := dc.callSeen[name]; ok {
		return
	}
	if dc.callSeen == nil {
		dc.callSeen = map[string]struct{}{}
	}
	dc.callSeen[name] = struct{}{}
	dc.calls = append(dc.calls, name)
}

// Unresolved stands in for a bare name the expression's bindings could not
// resolve before it ran. A name in a branch the program skips never resolves,
// as php resolves a constant only where it evaluates one.
type Unresolved struct {
	Err error
}

// Lazy is a value built where the program evaluates it, not when the
// expression's bindings are filled: a closure literal captures what its
// variables hold at that point of the expression, so `->map($f = fn () => 1)
// ->map(fn () => $f())` reads the closure the first call assigned.
type Lazy func() any

func slotRead(slot int) closure {
	return func(env *Env) (any, error) {
		v := env.Vars[slot]
		if lz, ok := v.(Lazy); ok {
			v = lz()
			env.Vars[slot] = v
		}
		if u, ok := v.(*Unresolved); ok {
			return nil, u.Err
		}
		return v, nil
	}
}

// baseCall evaluates args and calls a base-env entry, borrowing the arena.
func baseCall(name string, args []closure) closure {
	if scratchName(name) {
		return scratchCall(name, args)
	}
	return func(env *Env) (any, error) {
		fn, ok := env.Base[name].(func(...any) (any, error))
		if !ok {
			return nil, fmt.Errorf("cannot call %s: not a function", name)
		}
		in := make([]any, len(args))
		for i, c := range args {
			v, err := c(env)
			if err != nil {
				return nil, err
			}
			in[i] = v
		}
		return fn(in...)
	}
}

// scratchName reports whether a helper's argument slice provably ends with the call.
func scratchName(name string) bool {
	switch name {
	case "__get", "__set", "__var", "__classconst", "__staticprop",
		"__callablemember", "__callable", "__ref", "__refexpr", "__phpx_refassign", "__phpx_refarg", "__phpx_varvar", "__phpx_varvar_set", "__phpx_traverse", "__call":
		return true
	}
	return false
}

// scratchCall is baseCall over the environment's arena, popping the arguments on return.
func scratchCall(name string, args []closure) closure {
	return func(env *Env) (any, error) {
		fn, ok := env.Base[name].(func(...any) (any, error))
		if !ok {
			return nil, fmt.Errorf("cannot call %s: not a function", name)
		}
		base := len(env.Scratch)
		for _, c := range args {
			v, err := c(env)
			if err != nil {
				// Drop the references the arguments that did run left.
				clear(env.Scratch[base:])
				env.Scratch = env.Scratch[:base]
				return nil, err
			}
			env.Scratch = append(env.Scratch, v)
		}
		in := env.Scratch[base:len(env.Scratch):len(env.Scratch)]
		result, err := fn(in...)
		// The values leave the arena here, so the environment's release
		// clears an empty tail instead of the whole capacity.
		clear(in)
		env.Scratch = env.Scratch[:base]
		return result, err
	}
}
