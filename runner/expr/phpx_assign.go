package expr

import (
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// phpxAssignExpr compiles an assignment used as an expression whose target is
// not a plain variable, or whose operator is compound: `self::$i = new self`,
// `$a['k'] = v`, `$o->p .= 'x'`. The write goes through the runtime's own
// assignment, `__phpx_assign`, installed beside `__set` by the environment.
// It reports false for a `$var =` assignment, which upstream compiles.
func (dc *directCompiler) phpxAssignExpr(e model.Expr) (closure, bool, error) {
	n, ok := e.(*model.AssignExpr)
	if !ok {
		return nil, false, nil
	}
	if _, plain := modelutil.UnwrapParenthesized(n.Target).(*model.Var); plain && (n.Op == "=" || n.Op == "") {
		return nil, false, nil
	}
	// `$a[$k] ??= v` carries a coalesce marked Assign as its value. Compiling
	// that value reads the target, and a second write would read it again; php
	// evaluates the base and key once. The runtime's assignment owns the form.
	if co, ok := n.Value.(*model.Coalesce); ok && co.Assign {
		return dc.markCall(n), true, nil
	}
	val, err := dc.compile(n.Value)
	if err != nil {
		return nil, true, err
	}
	return baseCall("__phpx_assign", []closure{constClosure(n), val}), true, nil
}

// compileBranch compiles one arm of a conditional. A bare constant arm reads
// its value when the arm runs: the slot snapshot of the rest of the expression
// is taken before it starts, and `defined('X') ? X : false` would raise for the
// arm that never runs.
func (dc *directCompiler) compileBranch(e model.Expr) (closure, error) {
	if v, ok := modelutil.UnwrapParenthesized(e).(*model.Var); ok && v.Const {
		return baseCall("__var", []closure{constClosure(v.Name), constClosure(true)}), nil
	}
	return dc.compile(e)
}
