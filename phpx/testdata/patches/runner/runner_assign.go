package runner

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// This file mutates storage a script names: assignment and unset across every
// lvalue shape, the read an increment makes first, the compound operators both
// resolve through. The container a write lands in is assign_container.go,
// and the writes that reach a binding's native Go value assign_go.go.

// execAssign mutates a variable, property or array element through assignValue.
func (rt *Runtime) execAssign(n *model.Assign, scope *Scope) error {
	_, err := rt.assignValue(n.Target, n.Op, n.Value, scope)
	return err
}

// assignValue stores value in target, returning the value now held.
func (rt *Runtime) assignValue(target model.Expr, op string, value model.Expr, scope *Scope) (any, error) {
	// `$a ??= b` reads the target once and stores only while it answers null:
	// storing the value already there would write a string offset php leaves
	// untouched. See coalesceAssign.
	if co, ok := value.(*model.Coalesce); ok && co.Assign {
		return rt.coalesceAssign(target, co.Right, scope)
	}
	if src, ok := phpxIsRefAssign(op, value); ok {
		return rt.phpxRefAssign(target, src, scope)
	}
	// php resolves the container, the key and the receiver of the target before
	// the value, the order `$m[$i++] = $i` reads. A target that names storage
	// runs nothing and takes the value first.
	switch tgt := modelutil.UnwrapParenthesized(target).(type) {
	case *model.Index:
		return rt.assignIndex(tgt, op, value, scope)
	case *model.PropAccess:
		return rt.assignProp(tgt, op, value, scope)
	case *model.Deref:
		return rt.assignDeref(tgt, op, value, scope)
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	bindConstructorID(target, value, op, rhs)

	switch tgt := modelutil.UnwrapParenthesized(target).(type) {
	case *model.Var:
		// A plain assignment writes rhs and reads no current value: the map
		// lookup is the cost a `$name = ...` in a handler paid per request.
		next := rhs
		if op != "" && op != "=" && op != "[]=" {
			cur, _ := scope.Get(tgt.Name)
			var err error
			next, err = applyAssignOp(op, cur, rhs)
			if err != nil {
				return nil, err
			}
		}
		rt.setVar(scope, tgt.Name, next)
		return next, nil

	case *model.ListExpr:
		// list($a, $b) = $arr destructures by position (integer keys). The
		// loop below reads the source through helperIndex; a binding returning
		// a native []string destructures like an *Array.
		if err := rt.assignTo(tgt, rhs, scope); err != nil {
			return nil, err
		}
		return rhs, nil

	case *model.StaticProp:
		name, err := rt.phpxStaticName(tgt, scope)
		if err != nil {
			return nil, err
		}
		bag, err := rt.staticStorageFor(tgt.Class, name, scope)
		if err != nil {
			return nil, err
		}
		// A property a `&` binding named holds its slot, which a write updates
		// in place so the binding sees it.
		if cell, ok := bag[name].(*model.Cell); ok {
			next, err := applyAssignOp(op, cell.V, rhs)
			if err != nil {
				return nil, err
			}
			cell.Set(next)
			return next, nil
		}
		next, err := applyAssignOp(op, bag[name], rhs)
		if err != nil {
			return nil, err
		}
		bag[name] = next
		return next, nil

	default:
		return nil, fmt.Errorf("assign: unsupported target %T", target)
	}
}

// assignIndex stores value at one element, returning the element's value.
func (rt *Runtime) assignIndex(tgt *model.Index, op string, value model.Expr, scope *Scope) (any, error) {
	if err := rt.phpxIndirectWrite(tgt.Base, scope); err != nil {
		return nil, err
	}
	// phpx: a write that reaches through an ArrayAccess element the object
	// answers by reference reads it, writes into it and stores it back.
	if done, result, err := rt.phpxArrayAccessElementWrite(tgt, op, value, scope); done {
		return result, err
	}
	base, err := rt.container(tgt.Base, scope)
	if err != nil {
		return nil, err
	}
	appendValue := op == "[]=" || tgt.Index == nil
	var key any
	if !appendValue {
		if key, err = rt.Eval(tgt.Index, scope); err != nil {
			return nil, err
		}
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	arr, ok := base.(*model.Array)
	if !ok {
		if done, err := rt.phpxStringOffset(tgt, base, op, rhs, scope); done {
			return rhs, err
		}
		if done, err := rt.phpxArrayAccessSet(tgt, base, op, rhs, scope); done {
			return rhs, err
		}
		// Native Go collections are writable where Go itself allows: a map
		// takes a new or replacement entry, a slice an overwrite of an
		// element. Only `$a[] =` needs an *Array, since a slice
		// cannot grow through the interface that holds it.
		if appendValue {
			if next, done, err := rt.phpxAppendSlice(tgt, base, rhs, scope); done {
				return next, err
			}
			return nil, fmt.Errorf("assign: cannot append to %T; a binding whose result is appended to must return *model.Array", base)
		}
		var stored any
		err = assignGoIndex(base, key, func(current any) (any, error) {
			next, err := applyAssignOp(op, current, rhs)
			stored = next
			return next, err
		})
		return stored, err
	}
	if appendValue {
		arr.Append(rhs)
		return rhs, nil
	}
	k := normalizeKey(key)
	cur, present := arr.Get(k)
	if !present && op != "" && op != "=" && op != "[]=" {
		// A compound assignment reads the element before it writes, and php
		// warns when the array does not hold it.
		rt.phpxIndexWarn(base, k)
	}
	next, err := applyAssignOp(op, cur, rhs)
	if err != nil {
		return nil, err
	}
	arr.Set(k, next)
	return next, nil
}

// assignProp stores value in one property, returning the property's value.
func (rt *Runtime) assignProp(tgt *model.PropAccess, op string, value model.Expr, scope *Scope) (any, error) {
	base, err := rt.Eval(tgt.Base, scope)
	if err != nil {
		return nil, err
	}
	name, err := rt.propName(tgt, scope)
	if err != nil {
		return nil, err
	}
	rhs, err := rt.Eval(value, scope)
	if err != nil {
		return nil, err
	}
	rhs = phpxCopyRead(value, rt.phpxOwned(rhs))
	if obj, ok := base.(*model.Object); ok {
		if op == "=" || op == "" {
			if handled, err := rt.phpxHookSet(obj, name, rhs, scope); handled {
				return rhs, err
			}
			if handled, err := rt.phpxMagicSet(obj, name, rhs, scope); handled {
				return rhs, err
			}
			if err := rt.phpxPropAccess(obj, name, scope); err != nil {
				return nil, err
			}
			// phpx: a private property an ancestor declared and the class
			// redeclared is written in that ancestor's own slot when the running
			// body is its.
			slot := rt.phpxSlotKey(obj, name, scope)
			next := rt.phpxCoerceProperty(obj, slot, rhs)
			obj.SetProp(slot, next)
			return next, nil
		}
		cur, err := rt.phpxReadProp(obj, name, scope)
		if err != nil {
			return nil, err
		}
		next, err := applyAssignOp(op, cur, rhs)
		if err != nil {
			return nil, err
		}
		if handled, err := rt.phpxHookSet(obj, name, next, scope); handled {
			return next, err
		}
		if handled, err := rt.phpxMagicSet(obj, name, next, scope); handled {
			return next, err
		}
		if err := rt.phpxPropAccess(obj, name, scope); err != nil {
			return nil, err
		}
		slot := rt.phpxSlotKey(obj, name, scope)
		next = rt.phpxCoerceProperty(obj, slot, next)
		obj.SetProp(slot, next)
		return next, nil
	}
	var stored any
	err = assignGoField(base, name, func(current any) (any, error) {
		next, err := applyAssignOp(op, current, rhs)
		stored = next
		return next, err
	})
	return stored, err
}

func bindConstructorID(target, value model.Expr, op string, result any) {
	if op != "" && op != "=" {
		return
	}
	variable, ok := modelutil.UnwrapParenthesized(target).(*model.Var)
	if !ok {
		return
	}
	if _, ok := modelutil.UnwrapParenthesized(value).(*model.New); !ok {
		return
	}
	if identifiable, ok := result.(interface{ SetID(string) }); ok {
		identifiable.SetID(variable.Name)
	}
}

// propName resolves the property name of an access, the value `$obj->$name` supplying one.
func (rt *Runtime) propName(tgt *model.PropAccess, scope *Scope) (string, error) {
	if tgt.NameExpr == nil {
		return tgt.Name, nil
	}
	v, err := rt.Eval(tgt.NameExpr, scope)
	if err != nil {
		return "", err
	}
	return phpString(v), nil
}

// assignable reports whether e names storage a write can reach.
func assignable(e model.Expr) bool {
	switch modelutil.UnwrapParenthesized(e).(type) {
	case *model.Var, *model.Index, *model.PropAccess, *model.StaticProp:
		return true
	}
	return false
}

func (rt *Runtime) readLValue(target model.Expr, scope *Scope) (any, error) {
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

// assignTo writes an already-evaluated value into an lvalue under plain `=` semantics.
func (rt *Runtime) assignTo(target model.Expr, val any, scope *Scope) error {
	switch tgt := modelutil.UnwrapParenthesized(target).(type) {
	case *model.Var:
		rt.setVar(scope, tgt.Name, val)
		return nil
	case *model.PropAccess:
		base, err := rt.Eval(tgt.Base, scope)
		if err != nil {
			return err
		}
		name, err := rt.propName(tgt, scope)
		if err != nil {
			return err
		}
		if obj, ok := base.(*model.Object); ok {
			if handled, err := rt.phpxHookSet(obj, name, val, scope); handled {
				return err
			}
			if handled, err := rt.phpxMagicSet(obj, name, val, scope); handled {
				return err
			}
			if err := rt.phpxPropAccess(obj, name, scope); err != nil {
				return err
			}
			name = rt.phpxSlotKey(obj, name, scope)
		}
		return storeProp(base, name, val)
	case *model.StaticProp:
		name, err := rt.phpxStaticName(tgt, scope)
		if err != nil {
			return err
		}
		bag, err := rt.staticStorageFor(tgt.Class, name, scope)
		if err != nil {
			return err
		}
		if cell, ok := bag[name].(*model.Cell); ok {
			cell.Set(val)
			return nil
		}
		bag[name] = val
		return nil
	case *model.Index:
		base, err := rt.container(tgt.Base, scope)
		if err != nil {
			return err
		}
		if _, isArr := base.(*model.Array); !isArr {
			if done, err := rt.phpxArrayAccessSet(tgt, base, "=", val, scope); done {
				return err
			}
		}
		if tgt.Index == nil {
			arr, ok := base.(*model.Array)
			if !ok {
				if _, done, err := rt.phpxAppendSlice(tgt, base, val, scope); done {
					return err
				}
				return fmt.Errorf("assign: cannot append to %T; a binding whose result is appended to must return *model.Array", base)
			}
			arr.Append(val)
			return nil
		}
		key, err := rt.Eval(tgt.Index, scope)
		if err != nil {
			return err
		}
		return storeIndex(base, key, val)
	case *model.ListExpr:
		// A nested pattern, `[[$a, $b], $c] = $rows`, destructures its element.
		// A value that is no array gives every target null, as php does.
		isList := modelutil.IsCollection(val)
		for i, el := range tgt.Elems {
			if el == nil {
				continue
			}
			var part any
			if isList {
				part = helperIndex(val, int64(i))
			} else if obj, ok := val.(*model.Object); ok {
				part = rt.phpxListPart(obj, int64(i))
			}
			// A destructured element is a value of its own, the copy php makes.
			part = modelutil.CopyArrayValue(part)
			if err := rt.assignTo(el, part, scope); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("assign: unsupported list() element %T", target)
	}
}

// applyAssignOp resolves a compound-assignment operator, reporting an error where the binary operator does.
func applyAssignOp(op string, cur, rhs any) (any, error) {
	switch op {
	case "", "=", "[]=":
		return rhs, nil
	case ".=":
		return phpString(cur) + phpString(rhs), nil
	case "+=", "-=", "*=", "/=", "%=", "**=":
		return phpArith(strings.TrimSuffix(op, "="), cur, rhs)
	case "&=", "|=", "^=", "<<=", ">>=":
		return phpBitwise(strings.TrimSuffix(op, "="), cur, rhs)
	default:
		return rhs, nil
	}
}
