package expr

import (
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// phpxOffsetCall runs an ArrayAccess operation through the runtime helper the
// environment carries beside __set.
func phpxOffsetCall(env *Env, op string, obj *model.Object, rest ...any) (any, error) {
	fn, ok := env.Base["__phpx_offset"].(func(...any) (any, error))
	if !ok {
		return nil, nil
	}
	return fn(append([]any{op, obj}, rest...)...)
}

// phpxQuietIndex compiles isset($object[$k]) and empty($object[$k]) over an
// ArrayAccess object: isset asks offsetExists alone and empty adds offsetGet
// when it answers true, as php does. Any other operand compiles as it does
// everywhere else, which the false in the second result says.
func (dc *directCompiler) phpxQuietIndex(call string, arg model.Expr) (closure, bool, error) {
	idx, ok := modelutil.UnwrapParenthesized(arg).(*model.Index)
	if !ok || idx.Index == nil {
		return nil, false, nil
	}
	base, err := dc.compile(idx.Base)
	if err != nil {
		return nil, true, err
	}
	key, err := dc.compile(idx.Index)
	if err != nil {
		return nil, true, err
	}
	plain, err := dc.compile(arg)
	if err != nil {
		return nil, true, err
	}
	isEmpty := strings.EqualFold(call[strings.LastIndexByte(call, '\\')+1:], "empty")
	// The bracket covers the whole read, the base and the key it evaluates to
	// reach the branch as well as the read itself: isset($a['x']['y']) reads
	// $a['x'] first, and php raises nothing for either.
	read := func(env *Env) (any, error) {
		b, err := base(env)
		if err != nil {
			return nil, err
		}
		obj, isObj := b.(*model.Object)
		if str, isStr := b.(string); isStr {
			k, err := key(env)
			if err != nil {
				return nil, err
			}
			if !phpxStringOffsetSet(str, k) {
				return nil, nil
			}
			return plain(env)
		}
		if !isObj {
			return plain(env)
		}
		k, err := key(env)
		if err != nil {
			return nil, err
		}
		exists, err := phpxOffsetCall(env, "exists", obj, k)
		if err != nil || exists == nil || exists == false {
			return nil, err
		}
		if !isEmpty {
			return true, nil
		}
		return phpxOffsetCall(env, "get", obj, k)
	}
	return phpxQuietMagic(read, call, arg), true, nil
}

// phpxCoalesceIndex compiles `$base[$k] ?? $r` for an ArrayAccess object, an
// array, a map, a string or a scalar: the read asks offsetExists and calls
// offsetGet only when it answers true, so a key the object does not hold reads
// as null the way php's ?? reads it, and the plain read raises no undefined-key
// warning, which php's ?? suppresses too.
func (dc *directCompiler) phpxCoalesceIndex(idx *model.Index) (closure, bool, error) {
	if idx.Index == nil {
		return nil, false, nil
	}
	base, err := dc.compile(idx.Base)
	if err != nil {
		return nil, true, err
	}
	key, err := dc.compile(idx.Index)
	if err != nil {
		return nil, true, err
	}
	fn := dc.h.Index
	okFn := dc.h.IndexOK
	// The base and the key are reads ?? never warns about: $a['x']['y'] ?? $d
	// reads $a['x'] on the way, and php raises nothing for it.
	base, key = phpxQuietRead(base), phpxQuietRead(key)
	return func(env *Env) (any, error) {
		b, err := base(env)
		if err != nil {
			return nil, err
		}
		i, err := key(env)
		if err != nil {
			return nil, err
		}
		obj, isObj := b.(*model.Object)
		if !isObj {
			if okFn != nil {
				// A missing key reads as null, so ?? takes the right side
				// even where a plain read answers "" (a byte outside a string).
				if v, present := okFn(b, i); present {
					return v, nil
				}
				return nil, nil
			}
			return fn(b, i), nil
		}
		exists, err := phpxOffsetCall(env, "exists", obj, i)
		if err != nil {
			return nil, err
		}
		if exists == nil || exists == false {
			return nil, nil
		}
		return phpxOffsetCall(env, "get", obj, i)
	}, true, nil
}

// phpxStringOffsetSet reports whether isset($string[$k]) holds: an integer
// offset, or a string that spells one, inside the string counted from either end.
func phpxStringOffsetSet(s string, k any) bool {
	var i int64
	switch t := k.(type) {
	case int64:
		i = t
	case int:
		i = int64(t)
	case bool:
		if t {
			i = 1
		}
	case float64:
		i = int64(t)
	case string:
		n, ok := phpval.StringNumber(t)
		v, isInt := n.(int64)
		if !ok || !isInt {
			return false
		}
		i = v
	default:
		return false
	}
	if i < 0 {
		i += int64(len(s))
	}
	return i >= 0 && i < int64(len(s))
}
