package runner

import (
	"fmt"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// readLValue reads the current value of an increment or compound-assignment target.
func (rt *Runtime) readLValue(target model.Expr, scope *Scope) (any, error) {
	return rt.readLValueOp(target, scope, "")
}

func (rt *Runtime) readLValueOp(target model.Expr, scope *Scope, mode string) (any, error) {
	switch tgt := modelutil.UnwrapParenthesized(target).(type) {
	case *model.Var:
		v, _ := scope.Get(tgt.Name)
		return v, nil
	case *model.PropAccess:
		base, err := rt.Eval(tgt.Base, scope)
		if err != nil {
			return nil, err
		}
		name, err := rt.propName(tgt, scope)
		if err != nil {
			return nil, err
		}
		obj, ok := base.(*model.Object)
		if !ok {
			return nil, fmt.Errorf("assign: %q is not an object property", name)
		}
		return rt.phpxReadProp(obj, name, scope)
	case *model.StaticProp:
		name, err := rt.phpxStaticName(tgt, scope)
		if err != nil {
			return nil, err
		}
		bag, err := rt.staticStorageFor(tgt.Class, name, scope)
		if err != nil {
			return nil, err
		}
		if cell, ok := bag[name].(*model.Cell); ok {
			return cell.V, nil
		}
		return bag[name], nil
	case *model.Index:
		base, err := rt.Eval(tgt.Base, scope)
		if err != nil {
			return nil, err
		}
		if handled, err := rt.phpxStringOffsetReadOpError(base, tgt, scope, mode); handled {
			return nil, err
		}
		arr, ok := base.(*model.Array)
		if !ok {
			return nil, fmt.Errorf("assign: target is not an array")
		}
		if tgt.Index == nil {
			return nil, fmt.Errorf("assign: [] append target is write-only")
		}
		key, err := rt.Eval(tgt.Index, scope)
		if err != nil {
			return nil, err
		}
		key = normalizeKey(key)
		v, present := arr.Get(key)
		if !present {
			// A compound assignment reads the element first, and php warns
			// when the array does not hold it.
			rt.phpxIndexWarn(base, key)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("assign: unsupported target %T", target)
	}
}
