package runner

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
	"github.com/titpetric/phpx/runner/expr"
)

// This file implements the PHP-semantic helpers the expression engine calls:
// PHP's ordered hybrid arrays, lenient index/property access, dynamic method
// dispatch (PHP objects vs. forwarded Go values), and object construction.
// Keeping them in Go means PHP semantics have one home.

// helperConcat implements PHP's `.` string concatenation with stringy coercion.
func helperConcat(a, b any) string {
	return phpString(a) + phpString(b)
}

// helperPair builds one array entry; key may be nil for list-style append.
func helperPair(key, val any) model.ArrayItemValue {
	return model.ArrayItemValue{Key: key, Val: val}
}

// helperArray builds an ordered array and assigns unkeyed items the next integer index.
func helperArray(items ...model.ArrayItemValue) *model.Array {
	arr := model.NewArraySize(len(items))
	for _, it := range items {
		if it.Key == nil {
			arr.Append(it.Val)
		} else {
			arr.Set(normalizeKey(it.Key), it.Val)
		}
	}
	return arr
}

// stringOffset reports whether idx names a string byte, and its offset.
func stringOffset(idx any) (int64, bool) {
	switch x := idx.(type) {
	case int, int64, float64, bool:
		return toInt(x), true
	case string:
		trimmed := strings.TrimSpace(x)
		if trimmed == "" {
			return 0, false
		}
		if _, err := strconv.ParseInt(trimmed, 10, 64); err != nil {
			return 0, false
		}
		return toInt(trimmed), true
	case nil:
		return 0, true
	}
	if _, ok := modelutil.GoWiden(idx); ok {
		return toInt(idx), true
	}
	return 0, false
}

// helperIndex reads base[idx] for arrays, maps and slices.
func helperIndex(base, idx any) any {
	switch b := base.(type) {
	case *model.Array:
		v, _ := b.Get(normalizeKey(idx))
		return v
	case model.Keyed:
		return b.Read(keyString(idx))
	case string, []byte:
		// String offset: $s[$i] is the byte at position i, as PHP's is and it
		// agrees with strlen and with the offsets strpos and
		// PREG_OFFSET_CAPTURE report. A negative offset counts from the end.
		// mb_substr($s, $i, 1) is the character read.
		//
		// A []byte takes the same branch, read as the string it holds. It does
		// not read as a list of integers. See phpval.Bytes.
		text := phpString(base)
		i, numeric := stringOffset(idx)
		if !numeric {
			// php refuses a key that spells no integer on a string, where an
			// array takes it as a name. No byte sits at one.
			return nil
		}
		if i < 0 {
			i += int64(len(text))
		}
		if i < 0 || i >= int64(len(text)) {
			// `isset`, `empty` and `??` read this value. A byte the string does
			// not hold answers for all three. php answers the empty
			// string here and raises a warning. The read is a defect either
			// way.
			return nil
		}
		return text[i : i+1]
	case map[string]any:
		// The shape a go binding returns. MapIndex copies every value out.
		if key, ok := idx.(string); ok {
			return b[key]
		}
		return b[keyString(idx)]
	case []any:
		i := toInt(idx)
		if i < 0 || i >= int64(len(b)) {
			return nil
		}
		return b[int(i)]
	case nil:
		return nil
	}
	rv := reflect.ValueOf(base)
	switch rv.Kind() {
	case reflect.Map:
		// coerceArg converts the key to the map's own type first. A script
		// index is an int64 or a string and reading a map[int]T with the value
		// passed straight to MapIndex panics and answers nothing.
		mapKey, ok := coerceArg(rv.Type().Key(), normalizeKey(idx))
		if !ok || !mapKey.Type().AssignableTo(rv.Type().Key()) {
			return nil
		}
		mv := rv.MapIndex(mapKey)
		if !mv.IsValid() {
			return nil
		}
		return mv.Interface()
	case reflect.Slice, reflect.Array:
		i := toInt(idx)
		if i < 0 || i >= int64(rv.Len()) {
			return nil
		}
		return rv.Index(int(i)).Interface()
	}
	return nil
}

// helperGet reads a property, a matching method becoming a callable bound to base.
func (rt *Runtime) helperGet(ref *scopeRef) func(base any, name string) any {
	return func(base any, name string) any {
		// A bound callable produced here can outlive its reading expression.
		// The closure copies the scope by value. The copy holds no reference.
		scope := ref.scope
		switch b := base.(type) {
		case *model.Object:
			if v, handled, err := rt.phpxHookGet(b, name, scope); handled {
				if err != nil {
					panic(callbackPanic{err: err})
				}
				return v
			}
			// phpx: a private property an ancestor declared and the class
			// redeclared reads from that ancestor's own slot, when the running
			// body is its.
			if v, ok := b.Prop(rt.phpxSlotKey(b, name, scope)); ok {
				hidden, err := rt.phpxPropVerdict(b, name, scope)
				if err != nil {
					if got, handled, merr := rt.phpxMagicGet(b, name, true, scope); handled {
						if merr != nil {
							panic(callbackPanic{err: merr})
						}
						return got
					}
					panic(callbackPanic{err: err})
				}
				if hidden {
					if got, handled, merr := rt.phpxMagicGet(b, name, true, scope); handled {
						if merr != nil {
							panic(callbackPanic{err: merr})
						}
						return got
					}
					return nil
				}
				return v
			}
			if got, handled, merr := rt.phpxMagicGet(b, name, false, scope); handled {
				if merr != nil {
					panic(callbackPanic{err: merr})
				}
				return got
			}
			// A method read without parentheses is a bound callable, except
			// under isset() and empty(), which ask whether a property exists.
			if b.Class != nil && !rt.phpxInQuiet() {
				if decl, ok := b.Class.Methods[name]; ok {
					return rt.newMethod(b, decl, scope)
				}
			}
			// phpx: a readonly property read before its first write raises.
			if err := rt.phpxUninitializedRead(b, name, scope); err != nil {
				panic(callbackPanic{err: err})
			}
			return nil
		case nil:
			return nil
		}
		rv := reflect.ValueOf(base)
		value := reflect.Indirect(rv)
		if value.Kind() == reflect.Struct {
			if index, ok := rt.structField(value.Type(), name); ok {
				if f, err := value.FieldByIndexErr(index); err == nil {
					// phpx: a nil host pointer is php's null, not a typed
					// value the formatter prints as an empty string.
					if (f.Kind() == reflect.Pointer || f.Kind() == reflect.Interface) && f.IsNil() {
						return nil
					}
					return f.Interface()
				}
			}
		}
		// A method read without parentheses is a bound callable, as in
		// `defer($db->close)` or `call_user_func_array($db->get, $args)`.
		// Return the runtime's uniform callable signature so indirect calls get
		// the same context injection and coercion as direct method calls.
		if m := rv.MethodByName(name); m.IsValid() {
			return rt.boundGoMethod(base, name, scope)
		}
		if m := methodByNameFold(rv, name); m.IsValid() {
			return rt.boundGoMethod(base, name, scope)
		}
		return nil
	}
}

func (rt *Runtime) boundGoMethod(base any, method string, scope *Scope) func(...any) (any, error) {
	return func(args ...any) (any, error) {
		return rt.callGoMethod(base, method, args, func() *Scope {
			if scope != nil {
				return scope
			}
			return rt.newScope()
		})
	}
}

// exprHelpers holds the stateless helpers, shareable across runtimes.
var exprHelpers = &expr.Helpers{
	Truthy:          phpTruthy,
	Concat:          helperConcat,
	Str:             phpString,
	Pair:            helperPair,
	Array:           helperArray,
	GoLit:           helperGoLit,
	Index:           helperIndex,
	Cast:            helperCast,
	Arith:           phpArith,
	Compare:         phpCompare,
	Spaceship:       phpSpaceship,
	CompareResult:   phpCompareResult,
	SpaceshipResult: phpSpaceshipResult,
	Bitwise:         phpBitwise,
	BitNot:          phpBitNot,
	InstanceOf:      phpInstanceOf,
	Negate:          phpNegate,
	PanicError: func(recovered any) error {
		return recoveredError(recovered, "expr")
	},
	Slotted: isSlotIdent,
}

// isSlotIdent reports whether name is a per-evaluation slot like v_ or c_.
func isSlotIdent(name string) bool {
	if name == "this" {
		return true
	}
	if strings.HasPrefix(name, "v_") || strings.HasPrefix(name, constIdentPrefix) {
		return true
	}
	if len(name) > 4 && name[:4] == "__cl" {
		for i := 4; i < len(name); i++ {
			if name[i] < '0' || name[i] > '9' {
				return false
			}
		}
		return true
	}
	return false
}

// helperCall dispatches a PHP method to the interpreter, else a Go method.
func (rt *Runtime) helperCall(ref *scopeRef) func(base any, methodValue any, args ...any) (any, error) {
	return func(base any, methodValue any, args ...any) (any, error) {
		scope := ref.scope
		// `$obj->$m(...)` arrives with the method name as a runtime value.
		method := phpString(methodValue)
		if obj, ok := base.(*model.Object); ok && obj.Class != nil {
			// phpx: a private method the running class declares is not
			// overridden by a child's method of the same name.
			if class, decl, ok := rt.phpxPrivateMethod(scope, obj.Class, method); ok {
				return rt.invokeMethodFrom(obj, class, decl, slices.Clone(args), scope)
			}
			if decl, ok := lookupPHPMethod(obj.Class, method); ok {
				if err := rt.phpxCheckVisible(scope, obj.Class, decl); err != nil {
					// php sends a call to an inaccessible method to __call.
					if out, handled, merr := rt.phpxMagicCall(obj, method, args, scope); handled {
						return out, merr
					}
					return nil, err
				}
				// The frame keeps its arguments for func_get_args. The slice
				// arriving here belongs to the expression arena; the call
				// borrows the slice. The frame receives a clone. expr.scratchName
				// names this clone as what makes __call safe on the arena.
				return rt.invokeMethod(obj, decl, slices.Clone(args), scope)
			}
			if host, ok := phpxHostValue(obj); ok && phpxHostHasMethod(host, method) {
				return rt.phpxHostCall(obj, host, method, args, scope)
			}
			if host, ok, err := rt.phpxHostLazy(obj, method, scope); err != nil {
				return nil, err
			} else if ok && phpxHostHasMethod(host, method) {
				return rt.phpxHostCall(obj, host, method, args, scope)
			}
			if out, handled, err := rt.phpxMagicCall(obj, method, args, scope); handled {
				return out, err
			}
		}
		return rt.callGoMethod(base, method, args, func() *Scope { return scope })
	}
}

func lookupPHPMethod(class *model.Class, method string) (*model.FuncDecl, bool) {
	if decl, ok := class.Methods[method]; ok {
		return decl, true
	}
	for name, decl := range class.Methods {
		if strings.EqualFold(name, method) {
			return decl, true
		}
	}
	return nil, false
}

// helperNew instantiates a class, applying field defaults and its constructor.
func (rt *Runtime) helperNew(ref *scopeRef) func(classValue any, args ...any) (any, error) {
	return func(classValue any, args ...any) (any, error) {
		scope := ref.scope
		// `new $className(...)` arrives with the class as a runtime value: a
		// string name, or an instance whose class it reuses, as PHP allows.
		var class string
		switch v := classValue.(type) {
		case string:
			class = v
		case *model.Object:
			if v.Class != nil {
				class = v.Class.Name
			}
		}
		if class == "" {
			return nil, fmt.Errorf("new: class name must be a string, got %T", classValue)
		}
		if len(rt.observers) > 0 {
			defer rt.trace(scope, "new "+class)()
		}

		class = strings.TrimPrefix(class, "\\")
		switch strings.ToLower(class) {
		case "self", "static", "parent":
			resolved, err := resolveCalledClass(class, scope)
			if err != nil {
				return nil, err
			}
			class = resolved
		}
		if !rt.hasClass(class) {
			if err := rt.autoload(class, scope); err != nil {
				return nil, err
			}
		}
		// A Go constructor takes precedence: `new Storage` becomes a native Go
		// value (storage, err := NewStorage(ctx)) with the context auto-injected
		// and any trailing error surfaced as a thrown error.
		if ctor, ok := rt.lookupConstructor(class); ok {
			v, err := rt.invokeEntry(ctor, args, scope)
			if err != nil {
				return nil, err
			}
			return v, nil
		}
		c, ok := rt.lookupClass(class)
		if !ok {
			return nil, fmt.Errorf("new: undefined class %q", class)
		}
		// The fork refuses `new` on a class that leaves a method without a
		// body; an untagged build instantiates it as upstream does.
		if err := phpxInstantiable(c); err != nil {
			return nil, err
		}
		obj := model.NewObject(c)
		// A class whose defaults are all scalar literals needs no scope to
		// evaluate them: php reads a constant expression, and the value is
		// the same every instance. Skipping the scope saves an allocation
		// and three writes per `new`, which a constructor loop pays a lot.
		var defaults *Scope
		literal := phpxLiteralDefaults(c)
		if !literal {
			defaults = rt.classDefaultScope(c, scope)
		}
		for _, f := range c.Fields {
			// phpx: a readonly property is uninitialized until its first write.
			if phpxUninitialized(f) {
				continue
			}
			var def any
			if f.Default != nil {
				if literal {
					def = phpxLiteralValue(f.Default)
				} else {
					v, err := rt.Eval(f.Default, defaults)
					if err != nil {
						return nil, err
					}
					def = v
				}
			}
			obj.SetProp(f.Name, def)
		}
		// A redeclared property leaves its ancestor's private slot beside it,
		// which php initializes with the ancestor's own default.
		if err := rt.phpxSeedShadow(obj, c, scope); err != nil {
			return nil, err
		}
		rt.phpxStampThrowable(obj, scope)
		// Constructor: prefer the modern __construct, fall back to the PHP4-style
		// method named after the class.
		ctor, ok := c.Methods["__construct"]
		if !ok {
			ctor, ok = c.Methods[class]
		}
		if !ok {
			// PHP4-style constructor named after the class's short name (the
			// part after the last namespace separator).
			if i := strings.LastIndexByte(class, '\\'); i >= 0 {
				ctor, ok = c.Methods[class[i+1:]]
			}
		}
		if ok {
			if err := rt.phpxCheckVisible(scope, c, ctor); err != nil {
				return nil, err
			}
			if _, err := rt.invokeMethod(obj, ctor, args, scope); err != nil {
				return nil, err
			}
		} else if err := rt.phpxHostInherit(obj, c, args, scope); err != nil {
			return nil, err
		}
		// The instance is alive from here, and php destroys it when its last
		// reference goes; see phpx_destruct.go.
		rt.phpxTrackInstance(obj)
		return obj, nil
	}
}

// phpxLiteralDefaults reports whether every initialized field's default is a scalar literal.
func phpxLiteralDefaults(c *model.Class) bool {
	for _, f := range c.Fields {
		if phpxUninitialized(f) || f.Default == nil {
			continue
		}
		lit, ok := f.Default.(*model.Lit)
		if !ok {
			return false
		}
		switch lit.Value.(type) {
		case nil, bool, int, int64, float64, string:
		default:
			return false
		}
	}
	return true
}

// phpxLiteralValue answers a scalar literal as Eval would: a Go int is a PHP int64.
func phpxLiteralValue(e model.Expr) any {
	lit, ok := e.(*model.Lit)
	if !ok {
		return nil
	}
	if n, ok := lit.Value.(int); ok {
		return int64(n)
	}
	return lit.Value
}
