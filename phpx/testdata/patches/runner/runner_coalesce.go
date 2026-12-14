package runner

import (
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// coalesceAssign stores value where target reads null, resolving the target once, as `$a[k()] ??= 1` resolves it.
func (rt *Runtime) coalesceAssign(target, value model.Expr, scope *Scope) (any, error) {
	switch tgt := modelutil.UnwrapParenthesized(target).(type) {
	case *model.Index:
		if tgt.Index != nil {
			return rt.coalesceIndex(tgt, value, scope)
		}
	case *model.PropAccess:
		return rt.coalesceProp(tgt, value, scope)
	}
	// A variable and a static property name their storage and run no
	// expression to reach it: the generic path reads the name twice.
	cur, err := rt.Eval(target, scope)
	if err != nil || cur != nil {
		return cur, err
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	return rhs, rt.assignTo(target, rhs, scope)
}

func (rt *Runtime) coalesceIndex(tgt *model.Index, value model.Expr, scope *Scope) (any, error) {
	base, err := rt.container(tgt.Base, scope)
	if err != nil {
		return nil, err
	}
	key, err := rt.Eval(tgt.Index, scope)
	if err != nil {
		return nil, err
	}
	// php reads an ArrayAccess element through offsetExists and offsetGet and
	// writes it through offsetSet. The array-shaped storage below knows none of
	// that. See phpxCoalesceElement.
	if result, done, err := rt.phpxCoalesceElement(base, key, value, scope); done {
		return result, err
	}
	// A key the container does not hold reads as null, so ??= stores; a key
	// that holds null stores too, and one that holds "" is left alone.
	if cur, present := helperIndexOK(base, key); present && cur != nil {
		return cur, nil
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	return rhs, storeIndex(base, key, rhs)
}

func (rt *Runtime) coalesceProp(tgt *model.PropAccess, value model.Expr, scope *Scope) (any, error) {
	base, err := rt.Eval(tgt.Base, scope)
	if err != nil {
		return nil, err
	}
	name, err := rt.propName(tgt, scope)
	if err != nil {
		return nil, err
	}
	if cur := rt.helperGet(&scopeRef{scope: scope})(base, name); cur != nil {
		return cur, nil
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	return rhs, storeProp(base, name, rhs)
}
