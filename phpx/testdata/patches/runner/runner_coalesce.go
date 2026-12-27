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
	cur, err := rt.readCoalesceProp(base, name, scope)
	if err != nil {
		return nil, err
	}
	if cur != nil {
		return cur, nil
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	// The write goes through the same path as `$obj->p = rhs`, so a magic or
	// attribute property reaches __set / setAttribute instead of a raw slot.
	if obj, ok := base.(*model.Object); ok {
		if handled, err := rt.phpxHookSet(obj, name, rhs, scope); handled {
			return rhs, err
		}
		if handled, err := rt.phpxMagicSet(obj, name, rhs, scope); handled {
			return rhs, err
		}
		if err := rt.phpxPropAccess(obj, name, scope); err != nil {
			return nil, err
		}
		slot := rt.phpxSlotKey(obj, name, scope)
		next := rt.phpxCoerceProperty(obj, slot, rhs)
		obj.SetProp(slot, next)
		return next, nil
	}
	return rhs, storeProp(base, name, rhs)
}

// readCoalesceProp reads the left side of `$obj->p ??= rhs` the way php does:
// isset() first, __get only when it answers true, and a quiet refusal as null.
func (rt *Runtime) readCoalesceProp(base any, name string, scope *Scope) (value any, err error) {
	rt.phpxQuietEnter(false)
	defer rt.phpxQuietLeave()
	defer func() {
		if recovered := recover(); recovered != nil {
			if carried, ok := recovered.(callbackPanic); ok {
				value, err = nil, carried.err
				return
			}
			panic(recovered)
		}
	}()
	return rt.helperGet(&scopeRef{scope: scope})(base, name), nil
}
