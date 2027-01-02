package engine

import (
	"github.com/titpetric/phpx/model"
)

// coerceHost binds a typed parameter through php's weak-mode rule.
type coerceHost interface {
	CoerceArg(decl *model.FuncDecl, class string, index int, v any) (any, error)
}

// coerceArg answers the value one positional argument binds for a typed parameter.
func (st *execState) coerceArg(def userFuncDef, class string, index int, v any) (any, error) {
	if def.decl == nil || index < 0 || index >= len(def.decl.Params) {
		return v, nil
	}
	host, ok := st.host.(coerceHost)
	if !ok {
		return v, nil
	}
	return host.CoerceArg(def.decl, class, index, v)
}

// argCountHost refuses a call that stops short of a required parameter.
type argCountHost interface {
	CheckArgumentCount(decl *model.FuncDecl, class string, got int) error
}

// enterUserFrame pushes def's frame, binding its receiver, positionals and variadic tail.
func (st *execState) enterUserFrame(def userFuncDef, class string, receiver any, hasReceiver bool, arguments []any) error {
	if def.decl != nil {
		if host, ok := st.host.(argCountHost); ok {
			if err := host.CheckArgumentCount(def.decl, class, len(arguments)); err != nil {
				return err
			}
		}
	}
	slots := def.paramSlots
	if hasReceiver {
		slots = slots[1:]
	}
	// Typed arguments convert before the callee frame exists, so a refused
	// call leaves the caller current for a catch clause to resume.
	bound := arguments
	if def.decl != nil {
		bound = make([]any, len(arguments))
		for i, value := range arguments {
			index := i
			if def.variadicSlot >= 0 && i >= len(slots) {
				index = len(slots)
			}
			coerced, err := st.coerceArg(def, class, index, value)
			if err != nil {
				return err
			}
			bound[i] = coerced
		}
	}
	st.callFrames = append(st.callFrames, callFrame{
		returnPC:    st.pc,
		locals:      st.locals,
		initialized: st.initialized,
		extras:      st.extras,
		refWrites:   st.refWrites,
		iterators:   st.iterators,
		deferMark:   len(st.deferred),
	})
	st.locals, st.initialized = st.frameSlots(len(st.program.localNames))
	st.extras = nil
	st.refWrites = nil
	st.iterators = nil
	if hasReceiver {
		receiverSlot := def.paramSlots[0]
		st.locals[receiverSlot], st.initialized[receiverSlot] = receiver, true
	}
	for i, slot := range slots {
		if i < len(bound) {
			st.locals[slot], st.initialized[slot] = bound[i], true
		}
	}
	if def.variadicSlot >= 0 {
		var rest []any
		if len(bound) > len(slots) {
			rest = bound[len(slots):]
		}
		items := make([]model.ArrayItemValue, len(rest))
		for i, value := range rest {
			items[i] = model.ArrayItemValue{Val: value}
		}
		st.locals[def.variadicSlot], st.initialized[def.variadicSlot] = st.host.Array(items), true
	}
	st.pc = def.entryPC
	return nil
}
