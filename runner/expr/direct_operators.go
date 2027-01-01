package expr

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// This file holds the direct compiler's operator sub-compilers: an
// interpolated string, which is a compiled concatenation, the unary operators
// and the binary operators. The dispatcher that reaches them is in
// direct.go.

// compileInterp compiles an interpolated string to one closure writing into a builder.
func (dc *directCompiler) compileInterp(n *model.Interp) (closure, error) {
	if len(n.Parts) == 0 {
		return constClosure(""), nil
	}
	if len(n.Parts) == 1 {
		if lit, isLit := n.Parts[0].(*model.Lit); isLit {
			return constClosure(lit.Value), nil
		}
	}
	parts, err := dc.compileArgs(n.Parts)
	if err != nil {
		return nil, err
	}
	str := dc.h.Str
	return func(env *Env) (any, error) {
		var out strings.Builder
		for _, part := range parts {
			v, err := part(env)
			if err != nil {
				return nil, err
			}
			out.WriteString(str(v))
		}
		return out.String(), nil
	}, nil
}

func (dc *directCompiler) compileUnary(n *model.Unary) (closure, error) {
	switch n.Op {
	case "!":
	case "@":
		// Error suppression brackets the operand at evaluation time; the
		// marked sub-expression evaluates through __eval under the lowered level.
		return dc.markCall(n), nil
	case "~", "-", "+":
	case "++", "--":
		// The value comes from the live scope at evaluation time and not
		// from the slot snapshot. The target is a general lvalue: the mark
		// re-enters the runtime, exactly as the transpiled form does
		// through __eval.
		return dc.markCall(n), nil
	default:
		return nil, fmt.Errorf("transpile: unsupported operator %q", n.Op)
	}
	x, err := dc.compile(n.X)
	if err != nil {
		return nil, err
	}
	switch n.Op {
	case "+":
		// PHP's unary plus is the numeric cast 0 + $x.
		fn := dc.h.Arith
		return func(env *Env) (any, error) {
			v, err := x(env)
			if err != nil {
				return nil, err
			}
			out, err := fn("+", int64(0), v)
			if err == nil && env.WarnArith != nil {
				env.WarnArith("+", int64(0), v)
			}
			return out, err
		}, nil
	case "!":
		truthy := dc.h.Truthy
		return func(env *Env) (any, error) {
			v, err := x(env)
			if err != nil {
				return nil, err
			}
			return !truthy(v), nil
		}, nil
	case "~":
		fn := dc.h.BitNot
		return func(env *Env) (any, error) {
			v, err := x(env)
			if err != nil {
				return nil, err
			}
			return fn(v), nil
		}, nil
	default:
		fn := dc.h.Negate
		return func(env *Env) (any, error) {
			v, err := x(env)
			if err != nil {
				return nil, err
			}
			return fn(v), nil
		}, nil
	}
}

func (dc *directCompiler) compileBinary(n *model.Binary) (closure, error) {
	// `instanceof` with a bare name on the right names the class. No constant
	// needs resolving.
	if n.Op == "instanceof" {
		if v, ok := modelutil.UnwrapParenthesized(n.Right).(*model.Var); ok && v.Const {
			l, err := dc.compile(n.Left)
			if err != nil {
				return nil, err
			}
			fn := dc.h.InstanceOf
			name := v.Name
			if lower := strings.ToLower(name); lower == "self" || lower == "static" || lower == "parent" {
				// The class the running body was written in (or called as, for
				// static), which only the live scope knows.
				resolve := baseCall("__classconst", []closure{constClosure(name), constClosure("class")})
				return func(env *Env) (any, error) {
					a, err := l(env)
					if err != nil {
						return nil, err
					}
					class, err := resolve(env)
					if err != nil {
						return nil, err
					}
					return fn(a, class), nil
				}, nil
			}
			return func(env *Env) (any, error) {
				a, err := l(env)
				if err != nil {
					return nil, err
				}
				return fn(a, name), nil
			}, nil
		}
	}

	l, err := dc.compile(n.Left)
	if err != nil {
		return nil, err
	}
	right := dc.compile
	if n.Op == "&&" || n.Op == "||" {
		right = dc.compileBranch // the arm may never run
	}
	r, err := right(n.Right)
	if err != nil {
		return nil, err
	}

	switch n.Op {
	case "&&", "||", "and", "or":
		truthy := dc.h.Truthy
		and := n.Op == "&&" || n.Op == "and"
		return func(env *Env) (any, error) {
			a, err := l(env)
			if err != nil {
				return nil, err
			}
			if truthy(a) != and {
				if env.Drop != nil {
					env.Drop(a)
				}
				return !and, nil
			}
			b, err := r(env)
			if err != nil {
				return nil, err
			}
			out := truthy(b)
			if env.Drop != nil {
				env.Drop(a)
				env.Drop(b)
			}
			return out, nil
		}, nil
	case "xor":
		truthy := dc.h.Truthy
		return binary2(l, r, func(a, b any) (any, error) { return truthy(a) != truthy(b), nil }), nil
	case "<=>":
		fn := dc.h.SpaceshipResult
		return binary2(l, r, fn), nil
	case ".":
		fn := dc.h.Concat
		return binary2(l, r, func(a, b any) (any, error) { return fn(a, b), nil }), nil
	case "instanceof":
		fn := dc.h.InstanceOf
		return binary2(l, r, func(a, b any) (any, error) { return fn(a, b), nil }), nil
	case "+", "-", "*", "/", "%", "**":
		fn := dc.h.Arith
		op := n.Op
		return func(env *Env) (any, error) {
			a, err := l(env)
			if err != nil {
				return nil, err
			}
			b, err := r(env)
			if err != nil {
				return nil, err
			}
			out, err := fn(op, a, b)
			if err == nil && env.WarnArith != nil {
				env.WarnArith(op, a, b)
			}
			if env.Drop != nil {
				env.Drop(a)
				env.Drop(b)
			}
			return out, err
		}, nil
	case "&", "|", "^", "<<", ">>":
		fn := dc.h.Bitwise
		op := n.Op
		return binary2(l, r, func(a, b any) (any, error) { return fn(op, a, b) }), nil
	case "==", "!=", "<>", "===", "!==", "<", "<=", ">", ">=":
		fn := dc.h.CompareResult
		op := n.Op
		return binary2(l, r, func(a, b any) (any, error) { return fn(op, a, b) }), nil
	}
	return nil, fmt.Errorf("transpile: unsupported operator %q", n.Op)
}

func binary2(l, r closure, apply func(a, b any) (any, error)) closure {
	return func(env *Env) (any, error) {
		a, err := l(env)
		if err != nil {
			return nil, err
		}
		b, err := r(env)
		if err != nil {
			return nil, err
		}
		out, err := apply(a, b)
		if env.Drop != nil {
			env.Drop(a)
			env.Drop(b)
		}
		return out, err
	}
}
