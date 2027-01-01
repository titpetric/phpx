package runner

import (
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// Eval compiles an expression to a closure chain once and reuses it. For a
// condition like `$i < 20000` that chain is heavier than the work it does: an
// environment is borrowed and returned, and the compiled expression is looked
// up by node identity, to compare two values. evalSimple evaluates an
// expression of literals and variables directly, with no environment and no
// cache lookup. Anything that can call, index, assign or reach a property is
// left to the compiled path.
//
// A simple node is pure: it reads a variable or a literal and applies an
// operator. Evaluating one before the walk discovers a non-simple sibling
// therefore repeats no effect, which is what lets this answer in one pass.

// evalSimple evaluates e when every node it needs is simple, false leaving it to the compiled path.
func (rt *Runtime) evalSimple(e model.Expr, scope *Scope) (any, bool, error) {
	e = modelutil.UnwrapParenthesized(e)
	switch n := e.(type) {
	case *model.Lit:
		// PHP integers are int64 everywhere else in the runtime.
		if i, ok := n.Value.(int); ok {
			return int64(i), true, nil
		}
		return n.Value, true, nil
	case *model.Var:
		ident := varIdent(n.Name)
		if n.Const {
			ident = constIdent(n.Name)
		}
		v, err := rt.resolveVar(n.Name, ident, scope)
		return v, true, err
	case *model.Unary:
		switch n.Op {
		case "!", "~", "-", "+":
		default:
			return nil, false, nil
		}
		v, ok, err := rt.evalSimple(n.X, scope)
		if !ok || err != nil {
			return nil, ok, err
		}
		switch n.Op {
		case "!":
			return !phpTruthy(v), true, nil
		case "~":
			return phpBitNot(v), true, nil
		case "-":
			return phpNegate(v), true, nil
		default:
			// Unary plus is the numeric cast 0 + $x.
			out, err := rt.phpxArith("+", int64(0), v)
			return out, true, err
		}
	case *model.Binary:
		return rt.evalBinarySimple(n, scope)
	}
	return nil, false, nil
}

// evalBinarySimple evaluates a binary operator over simple operands.
func (rt *Runtime) evalBinarySimple(n *model.Binary, scope *Scope) (any, bool, error) {
	switch n.Op {
	case "+", "-", "*", "/", "%", "**",
		"&", "|", "^", "<<", ">>",
		"==", "!=", "<>", "===", "!==", "<", "<=", ">", ">=",
		"&&", "||", "and", "or", "xor", "<=>":
	default:
		return nil, false, nil
	}
	left, ok, err := rt.evalSimple(n.Left, scope)
	if !ok || err != nil {
		return nil, ok, err
	}
	// A short-circuit form answers before the right operand runs. When it
	// does, the right operand's shape does not matter: php never reaches it.
	switch n.Op {
	case "&&", "and":
		if !phpTruthy(left) {
			return false, true, nil
		}
		right, ok, err := rt.evalSimple(n.Right, scope)
		if !ok || err != nil {
			return nil, ok, err
		}
		return phpTruthy(right), true, nil
	case "||", "or":
		if phpTruthy(left) {
			return true, true, nil
		}
		right, ok, err := rt.evalSimple(n.Right, scope)
		if !ok || err != nil {
			return nil, ok, err
		}
		return phpTruthy(right), true, nil
	}
	right, ok, err := rt.evalSimple(n.Right, scope)
	if !ok || err != nil {
		return nil, ok, err
	}
	switch n.Op {
	case "xor":
		return phpTruthy(left) != phpTruthy(right), true, nil
	case "<=>":
		out, err := phpSpaceshipResult(left, right)
		return out, true, err
	case "+", "-", "*", "/", "%", "**":
		out, err := rt.phpxArith(n.Op, left, right)
		return out, true, err
	case "&", "|", "^", "<<", ">>":
		out, err := phpBitwise(n.Op, left, right)
		return out, true, err
	default:
		out, err := phpCompareResult(n.Op, left, right)
		return out, true, err
	}
}
