package expr

import (
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// phpxElementReadsStorage reports whether an array literal's element reads an
// array out of storage that stays reachable: a variable, a property, a static
// property or an element. php copies it into the literal, and a handle shared
// there is written through later (a parser that snapshots `$this->stack` into
// an array and restores it).
func phpxElementReadsStorage(e model.Expr) bool {
	switch n := modelutil.UnwrapParenthesized(e).(type) {
	case *model.Var:
		return !n.Const
	case *model.PropAccess, *model.StaticProp, *model.Index:
		return true
	case *model.Ternary:
		// The shorthand `a ?: b` answers Cond's own value when it is truthy.
		then := n.Then
		if then == nil {
			then = n.Cond
		}
		return phpxElementReadsStorage(then) || phpxElementReadsStorage(n.Else)
	}
	return false
}

// phpxCopyElement wraps an element closure so an array read from storage is
// copied into the literal.
func phpxCopyElement(e model.Expr, c closure) closure {
	if !phpxElementReadsStorage(e) {
		return c
	}
	return func(env *Env) (any, error) {
		v, err := c(env)
		if arr, ok := v.(*model.Array); ok && err == nil {
			return modelutil.CopyArray(arr), nil
		}
		return v, err
	}
}
