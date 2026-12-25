//go:build phpx

package runner

import (
	"fmt"

	flatvm "github.com/titpetric/phpx/flatstack/engine"
	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// PhpxStringOffsetStrict reports whether this build refuses string offsets as php does.
func PhpxStringOffsetStrict() bool { return true }

// phpxOffsetError is the Error or TypeError php raises for a refused string
// offset operation. The class names the PHP class a catch clause matches.
type phpxOffsetError struct {
	class   string
	message string
}

// Error returns the message php prints for the refused operation.
func (e *phpxOffsetError) Error() string { return e.message }

// ThrowableClass names the PHP class a catch clause filters on.
func (e *phpxOffsetError) ThrowableClass() string { return e.class }

// phpxStringOffsetKey converts an index used on a string to an integer offset
// as php does: a number, a numeric string, a bool, a float or null converts,
// and anything else raises the TypeError php raises. A float, bool or null
// emits php's "String offset cast occurred" warning.
func (rt *Runtime) phpxStringOffsetKey(idx any) (int64, error) {
	switch k := idx.(type) {
	case int64:
		return k, nil
	case int:
		return int64(k), nil
	case float64:
		rt.PhpxWarning(2, "String offset cast occurred")
		return phpval.ToInt64(k), nil
	case bool:
		rt.PhpxWarning(2, "String offset cast occurred")
		if k {
			return 1, nil
		}
		return 0, nil
	case nil:
		rt.PhpxWarning(2, "String offset cast occurred")
		return 0, nil
	case string:
		if n, ok := phpval.StringNumber(k); ok {
			if i, isInt := n.(int64); isInt {
				return i, nil
			}
		}
		return 0, phpxStringOffsetTypeError(idx)
	}
	if widened, ok := modelutil.GoWiden(idx); ok {
		switch x := widened.(type) {
		case int64:
			return x, nil
		case float64:
			rt.PhpxWarning(2, "String offset cast occurred")
			return phpval.ToInt64(x), nil
		}
	}
	return 0, phpxStringOffsetTypeError(idx)
}

// phpxStringOffsetTypeError answers php's TypeError naming the offset's type.
func phpxStringOffsetTypeError(idx any) error {
	return &phpxOffsetError{
		class:   "TypeError",
		message: fmt.Sprintf("Cannot access offset of type %s on string", phpxOffsetKeyType(idx)),
	}
}

// phpxOffsetKeyType names the type php prints for a refused string offset.
func phpxOffsetKeyType(idx any) string {
	switch v := idx.(type) {
	case string:
		return "string"
	case *model.Array:
		return "array"
	case *model.Object:
		if v.Class != nil && v.Class.Name != "" {
			return v.Class.Name
		}
		return "object"
	}
	if PhpxIsResource(idx) {
		return "resource"
	}
	return phpDebugType(idx)
}

// phpxIndexError reports the TypeError a plain string offset read raises,
// unless the read sits inside isset(), empty() or ??, which php answers
// without one.
func (rt *Runtime) phpxIndexError(base, index any) error {
	if rt.phpxInQuiet() {
		return nil
	}
	if _, ok := base.(string); !ok {
		return nil
	}
	_, err := rt.phpxStringOffsetKey(index)
	return err
}

// phpxStringOffsetAssign computes the result of writing a string offset and
// answers the updated string and the value the assignment expression reads.
// A key that does not convert is a TypeError, an assign-op is an Error, and a
// negative offset before the start warns and leaves the string alone.
func (rt *Runtime) phpxStringOffsetAssign(s string, key any, op string, rhs any) (string, any, error) {
	rawAt, err := rt.phpxStringOffsetKey(key)
	if err != nil {
		return s, nil, err
	}
	if op != "" && op != "=" && op != "[]=" {
		return s, nil, &phpxOffsetError{class: "Error", message: "Cannot use assign-op operators with string offsets"}
	}
	at := rawAt
	if at < 0 {
		at += int64(len(s))
	}
	if at < 0 {
		rt.PhpxWarning(2, fmt.Sprintf("Illegal string offset %d", rawAt))
		return s, nil, nil
	}
	text, err := phpxStringOf(rhs)
	if err != nil {
		return s, nil, err
	}
	if text == "" {
		return s, nil, &phpxOffsetError{class: "Error", message: "Cannot assign an empty string to a string offset"}
	}
	stored := any(text[:1])
	if len(text) > 1 {
		rt.PhpxWarning(2, "Only the first byte will be assigned to the string offset")
	}
	b := []byte(s)
	for int64(len(b)) <= at {
		b = append(b, ' ')
	}
	b[at] = text[0]
	return string(b), stored, nil
}

// phpxStringOffset writes one byte of a string, `$s[0] = 'X'`: the string is
// rebuilt and stored back into the place it was read from. The first byte of
// the value is the one written, and an offset past the end pads with spaces.
// It reports false when base is not a string.
func (rt *Runtime) phpxStringOffset(target *model.Index, base any, key any, op string, rhs any, scope *Scope) (any, bool, error) {
	s, ok := base.(string)
	if !ok {
		return nil, false, nil
	}
	if target.Index == nil {
		return nil, true, &phpxOffsetError{class: "Error", message: "[] operator not supported for strings"}
	}
	next, stored, err := rt.phpxStringOffsetAssign(s, key, op, rhs)
	if err != nil {
		return nil, true, err
	}
	if next != s {
		if err := rt.assignTo(target.Base, next, scope); err != nil {
			return nil, true, err
		}
	}
	return stored, true, nil
}

// phpxStringOffsetAssignTo stores val into a string offset reached through
// assignTo, the path an assignment expression takes.
func (rt *Runtime) phpxStringOffsetAssignTo(target *model.Index, base any, val any, scope *Scope) (any, bool, error) {
	s, ok := base.(string)
	if !ok {
		return nil, false, nil
	}
	if target.Index == nil {
		return nil, true, &phpxOffsetError{class: "Error", message: "[] operator not supported for strings"}
	}
	key, err := rt.Eval(target.Index, scope)
	if err != nil {
		return nil, true, err
	}
	next, stored, err := rt.phpxStringOffsetAssign(s, key, "=", val)
	if err != nil {
		return nil, true, err
	}
	if next != s {
		if err := rt.assignTo(target.Base, next, scope); err != nil {
			return nil, true, err
		}
	}
	return stored, true, nil
}

// phpxStringOffsetReadOpError refuses the read side of a compound assignment
// or increment on a string offset with php's Error, after the key converts.
func (rt *Runtime) phpxStringOffsetReadOpError(base any, target *model.Index, scope *Scope, mode string) (bool, error) {
	if _, ok := base.(string); !ok {
		return false, nil
	}
	if target.Index == nil {
		return true, &phpxOffsetError{class: "Error", message: "[] operator not supported for strings"}
	}
	key, err := rt.Eval(target.Index, scope)
	if err != nil {
		return true, err
	}
	if _, err := rt.phpxStringOffsetKey(key); err != nil {
		return true, err
	}
	if mode == "incdec" {
		return true, &phpxOffsetError{class: "Error", message: "Cannot increment/decrement string offsets"}
	}
	return true, &phpxOffsetError{class: "Error", message: "Cannot use assign-op operators with string offsets"}
}

// phpxUnsetStringOffsetError refuses unset($string[$k]) with php's Error.
func phpxUnsetStringOffsetError(base any) error {
	if _, ok := base.(string); !ok {
		return nil
	}
	return &phpxOffsetError{class: "Error", message: "Cannot unset string offsets"}
}

// phpxFlatStringOffsetSet writes one string offset for the bytecode engine and
// answers the rebuilt base and the value the assignment expression reads.
func (rt *Runtime) phpxFlatStringOffsetSet(s string, key, value any, appendValue bool, op string, byRef bool) (string, any, error) {
	if appendValue {
		return s, nil, &phpxOffsetError{class: "Error", message: "[] operator not supported for strings"}
	}
	if byRef {
		if _, err := rt.phpxStringOffsetKey(key); err != nil {
			return s, nil, err
		}
		return s, nil, &phpxOffsetError{class: "Error", message: "Cannot create references to/from string offsets"}
	}
	return rt.phpxStringOffsetAssign(s, key, op, value)
}

// phpxFlatStringOffsetRef refuses a reference read from a string offset.
func (rt *Runtime) phpxFlatStringOffsetRef(base, key any) error {
	if _, ok := base.(string); !ok {
		return nil
	}
	if _, err := rt.phpxStringOffsetKey(key); err != nil {
		return err
	}
	return &phpxOffsetError{class: "Error", message: "Cannot create references to/from string offsets"}
}

// phpxFlatStringOffsetIncDec refuses an increment or decrement of a string offset.
func (rt *Runtime) phpxFlatStringOffsetIncDec(base, key any) error {
	if _, ok := base.(string); !ok {
		return nil
	}
	if _, err := rt.phpxStringOffsetKey(key); err != nil {
		return err
	}
	return &phpxOffsetError{class: "Error", message: "Cannot increment/decrement string offsets"}
}

// IndexRef refuses a reference into a string offset as php does.
func (h flatHost) IndexRef(base, index any) error {
	return h.runtime.phpxFlatStringOffsetRef(base, index)
}

// IndexIncDec refuses an increment on a string offset as php does.
func (h flatHost) IndexIncDec(base, index any) error {
	return h.runtime.phpxFlatStringOffsetIncDec(base, index)
}

// stringSetIndex writes a string offset and answers the rebuilt base to store.
func (h flatHost) stringSetIndex(s string, key, value any, appendValue bool, op string, byRef bool) (flatvm.IndexResult, error) {
	next, stored, err := h.runtime.phpxFlatStringOffsetSet(s, key, value, appendValue, op, byRef)
	if err != nil {
		return flatvm.IndexResult{}, err
	}
	if next == s {
		return flatvm.IndexResult{Stored: stored}, nil
	}
	return flatvm.IndexResult{Replacement: next, Stored: stored}, nil
}
