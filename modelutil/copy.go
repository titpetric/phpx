package modelutil

import (
	"github.com/titpetric/phpx/model"
)

// This file holds the two pieces of PHP's value semantics that a by-value
// `foreach` needs: what copying an array means, and whether a loop body would
// notice the difference.
//
// PHP arrays are values. `foreach ($rows as $row)` binds a copy.
// `$row["x"] = 1` edits the copy, and `$rows` stays untouched. `foreach ($rows
// as &$row)` binds the element itself. A copy is a handle over shared storage
// that splits at the first write, the pair model.Array.Clone makes and every
// mutator's Split finishes.
//
// A by-value loop still copies only when the body assigns through the loop
// variable. AssignsTo answers that, once per loop and not once per iteration,
// and the flatstack compiler asks it once per program. The copy it makes is now
// the handle, so the loop pays nothing for an element it only reads.

// CopyValue returns a value with PHP's assignment semantics applied: a
// copy-on-write handle for an array, anything else unchanged. An object is a
// handle in PHP too.
func CopyValue(v any) any {
	array, ok := v.(*model.Array)
	if !ok {
		// A plain Go slice or map a binding returned is a PHP array too, and a
		// copy of it has to take array_shift and an append the way one does.
		switch v.(type) {
		case []any, []string, map[string]any, []map[string]any:
			return CopyArray(ToArray(v))
		}
		return v
	}
	return CopyArray(array)
}

// CopyArray returns the copy php makes at assignment: a handle over a's
// storage, split into a copy of its own at the first write to either side.
func CopyArray(a *model.Array) *model.Array {
	return a.Clone()
}

// CopyArrayValue returns v with an array's handle cloned, so a container that
// stores it keeps a copy of its own and a write to one side splits. Anything
// else answers unchanged, including the native Go collections a binding owns.
func CopyArrayValue(v any) any {
	if arr, ok := v.(*model.Array); ok {
		return arr.Clone()
	}
	return v
}

// AssignsTo reports whether any statement in body writes through target's root
// name. A write to `$v["k"]` matches `$v`: it reaches inside the value.
func AssignsTo(target model.Expr, body []model.Stmt) bool {
	root := RootName(target)
	if root == "" {
		// A target without a name to root on matches nothing. Treat it as a
		// write the body makes.
		return true
	}
	return stmtsAssignTo(body, root)
}

// RootName returns the variable name at the root of an lvalue: `$v`, `$v["k"]`
// and `$v->p->q` all root at "v". It returns "" for anything else.
func RootName(e model.Expr) string {
	for {
		switch n := UnwrapParenthesized(e).(type) {
		case *model.Var:
			if n.Const {
				return ""
			}
			return n.Name
		case *model.Index:
			e = n.Base
		case *model.PropAccess:
			e = n.Base
		default:
			return ""
		}
	}
}

func stmtsAssignTo(stmts []model.Stmt, root string) bool {
	for _, s := range stmts {
		if stmtAssignsTo(s, root) {
			return true
		}
	}
	return false
}

func stmtAssignsTo(s model.Stmt, root string) bool {
	switch n := s.(type) {
	case *model.Assign:
		return RootName(n.Target) == root || listAssignsTo(n.Target, root) || exprAssignsTo(n.Value, root)
	case *model.ExprStmt:
		return exprAssignsTo(n.X, root)
	case *model.Echo:
		return exprsAssignTo(n.Args, root)
	case *model.If:
		return exprAssignsTo(n.Cond, root) || stmtsAssignTo(n.Then, root) || stmtsAssignTo(n.Else, root)
	case *model.For:
		return stmtAssignsTo(n.Init, root) || exprAssignsTo(n.Cond, root) ||
			stmtAssignsTo(n.Post, root) || stmtsAssignTo(n.Body, root)
	case *model.Foreach:
		// A nested loop that binds the same name rebinds it on every iteration,
		// which the enclosing loop counts as a write.
		return RootName(n.ValTarget) == root || RootName(n.KeyTarget) == root ||
			n.ValVar == root || n.KeyVar == root ||
			exprAssignsTo(n.Source, root) || stmtsAssignTo(n.Body, root)
	case *model.Switch:
		if exprAssignsTo(n.Cond, root) || stmtsAssignTo(n.Default, root) {
			return true
		}
		for _, c := range n.Cases {
			if exprAssignsTo(c.Value, root) || stmtsAssignTo(c.Body, root) {
				return true
			}
		}
	case *model.Try:
		if stmtsAssignTo(n.Body, root) || stmtsAssignTo(n.Finally, root) {
			return true
		}
		for _, c := range n.Catches {
			if c.Var == root || stmtsAssignTo(c.Body, root) {
				return true
			}
		}
	case *model.Return:
		return exprAssignsTo(n.Value, root)
	case *model.Throw:
		return exprAssignsTo(n.X, root)
	case *model.Unset:
		for _, t := range n.Targets {
			if RootName(t) == root {
				return true
			}
		}
	case *model.Include:
		// An included file is not visible here. It shares this scope.
		return true
	}
	return false
}

// listAssignsTo reports whether a list() destructuring target names root.
func listAssignsTo(target model.Expr, root string) bool {
	list, ok := UnwrapParenthesized(target).(*model.ListExpr)
	if !ok {
		return false
	}
	for _, el := range list.Elems {
		if el != nil && RootName(el) == root {
			return true
		}
	}
	return false
}

func exprsAssignTo(xs []model.Expr, root string) bool {
	for _, x := range xs {
		if exprAssignsTo(x, root) {
			return true
		}
	}
	return false
}

func exprAssignsTo(e model.Expr, root string) bool {
	switch n := e.(type) {
	case nil:
		return false
	case *model.AssignExpr:
		return RootName(n.Target) == root || listAssignsTo(n.Target, root) || exprAssignsTo(n.Value, root)
	case *model.Unary:
		// `$v++` and `--$v` write; all other unaries only read.
		if (n.Op == "++" || n.Op == "--") && RootName(n.X) == root {
			return true
		}
		return exprAssignsTo(n.X, root)
	case *model.Parenthesized:
		return exprAssignsTo(n.X, root)
	case *model.Binary:
		return exprAssignsTo(n.Left, root) || exprAssignsTo(n.Right, root)
	case *model.Interp:
		return exprsAssignTo(n.Parts, root)
	case *model.Coalesce:
		return exprAssignsTo(n.Left, root) || exprAssignsTo(n.Right, root)
	case *model.Ternary:
		return exprAssignsTo(n.Cond, root) || exprAssignsTo(n.Then, root) || exprAssignsTo(n.Else, root)
	case *model.Cast:
		return exprAssignsTo(n.X, root)
	case *model.Index:
		return exprAssignsTo(n.Base, root) || exprAssignsTo(n.Index, root)
	case *model.PropAccess:
		return exprAssignsTo(n.Base, root) || exprAssignsTo(n.NameExpr, root)
	case *model.MethodCall:
		return exprAssignsTo(n.Base, root) || exprsAssignTo(n.Args, root) || callWritesBack(n.Args, root)
	case *model.Call:
		// A shim with an output parameter writes back into the frame, and the
		// by-reference table is not visible from here.
		return exprsAssignTo(n.Args, root) || callWritesBack(n.Args, root)
	case *model.StaticCall:
		return exprsAssignTo(n.Args, root) || callWritesBack(n.Args, root)
	case *model.Invoke:
		return exprAssignsTo(n.Callee, root) || exprsAssignTo(n.Args, root) || callWritesBack(n.Args, root)
	case *model.New:
		return exprsAssignTo(n.Args, root) || callWritesBack(n.Args, root)
	case *model.ArrayLit:
		for _, it := range n.Items {
			if exprAssignsTo(it.Key, root) || exprAssignsTo(it.Val, root) {
				return true
			}
		}
	case *model.ListExpr:
		return exprsAssignTo(n.Elems, root)
	case *model.Closure:
		// A closure captures by value and its body cannot write to this frame.
		return false
	case *model.Include:
		return true
	}
	return false
}

// callWritesBack reports whether a call passes root to an output parameter.
func callWritesBack(args []model.Expr, root string) bool {
	// A callee may bind any argument to a by-reference parameter, so a variable
	// handed to a call is conservatively a write: Laravel's Arr::forget(&$array)
	// is reached through Arr::except($array) and the call must split the array
	// before the unset lands on the caller's handle.
	for _, arg := range args {
		if v, ok := UnwrapParenthesized(arg).(*model.Var); ok && !v.Const && v.Name == root {
			return true
		}
	}
	return false
}
