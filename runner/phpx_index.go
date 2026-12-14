package runner

import (
	"reflect"
	"strconv"

	"github.com/titpetric/phpx/model"
)

// helperIndex reads base[idx] for arrays, maps and slices.
func helperIndex(base, idx any) any {
	v, _ := helperIndexOK(base, idx)
	return v
}

// helperIndexOK reads base[idx] and reports whether the base held the key.
func helperIndexOK(base, idx any) (any, bool) {
	switch b := base.(type) {
	case *model.Array:
		return b.Get(normalizeKey(idx))
	case model.Keyed:
		key := keyString(idx)
		return b.Read(key), b.Has(key)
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
			return nil, true
		}
		if i < 0 {
			i += int64(len(text))
		}
		if i < 0 || i >= int64(len(text)) {
			// php answers the empty string here and raises "Uninitialized
			// string offset". `isset`, `empty` and `??` read this value and
			// answer false, true and the fallback.
			return "", false
		}
		return text[i : i+1], true
	case map[string]any:
		// The shape a go binding returns. MapIndex copies every value out.
		if key, ok := idx.(string); ok {
			v, ok := b[key]
			return v, ok
		}
		key := keyString(idx)
		v, ok := b[key]
		return v, ok
	case []any:
		i := toInt(idx)
		if i < 0 || i >= int64(len(b)) {
			return nil, false
		}
		return b[int(i)], true
	case nil:
		return nil, false
	}
	rv := reflect.ValueOf(base)
	switch rv.Kind() {
	case reflect.Map:
		// coerceArg converts the key to the map's own type first. A script
		// index is an int64 or a string and reading a map[int]T with the value
		// passed straight to MapIndex panics and answers nothing.
		mapKey, ok := coerceArg(rv.Type().Key(), normalizeKey(idx))
		if !ok || !mapKey.Type().AssignableTo(rv.Type().Key()) {
			return nil, false
		}
		mv := rv.MapIndex(mapKey)
		if !mv.IsValid() {
			return nil, false
		}
		return mv.Interface(), true
	case reflect.Slice, reflect.Array:
		i := toInt(idx)
		if i < 0 || i >= int64(rv.Len()) {
			return nil, false
		}
		return rv.Index(int(i)).Interface(), true
	}
	return nil, true
}

// phpxIndexWarn raises php's warning for a read of an index the base does not hold.
func (rt *Runtime) phpxIndexWarn(base, index any) {
	if rt.phpxInQuiet() {
		return
	}
	switch base.(type) {
	case *model.Array, model.Keyed, map[string]any, []any:
		rt.PhpxWarning(2, "Undefined array key "+phpxIndexLabel(index))
		return
	case string, []byte:
		if _, numeric := stringOffset(index); numeric {
			rt.PhpxWarning(2, "Uninitialized string offset "+phpxIndexLabel(index))
		}
		return
	}
	rv := reflect.ValueOf(base)
	switch rv.Kind() {
	case reflect.Map, reflect.Slice, reflect.Array:
		rt.PhpxWarning(2, "Undefined array key "+phpxIndexLabel(index))
	default:
		rt.PhpxWarning(2, "Trying to access array offset on "+phpxOffsetType(base))
	}
}

// phpxIndexLabel spells an index the way php names it in the warning.
func phpxIndexLabel(index any) string {
	switch key := normalizeKey(index).(type) {
	case int64:
		return strconv.FormatInt(key, 10)
	case string:
		return `"` + key + `"`
	case nil:
		return `""`
	}
	return phpString(normalizeKey(index))
}

// phpxOffsetType names the scalar php reports an offset read on.
func phpxOffsetType(base any) string {
	switch base.(type) {
	case nil:
		return "null"
	case bool:
		if base.(bool) {
			return "true"
		}
		return "false"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return "int"
	case float32, float64:
		return "float"
	}
	if _, ok := base.(string); ok {
		return "string"
	}
	return phpDebugType(base)
}
