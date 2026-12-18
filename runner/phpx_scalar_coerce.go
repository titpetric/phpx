//go:build phpx

package runner

import (
	"reflect"

	"github.com/titpetric/phpx/internal/phpval"
)

// phpxCoerceScalar converts a numeric string or a float to an integer
// parameter as php's coercive mode does. simshaun/recurr's `DateUtil` passes
// `$dt->format('Y')`, a string, to `DateTime::setDate()`, and the fork refused
// it where php reads 2026.
func phpxCoerceScalar(want reflect.Type, v any) (reflect.Value, bool) {
	switch want.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
	default:
		return reflect.Value{}, false
	}
	var n int64
	switch x := v.(type) {
	case string:
		if !phpval.IsNumericString(x) {
			return reflect.Value{}, false
		}
		n = phpval.Int(x)
	case float64:
		n = phpval.ToInt64(x)
	default:
		return reflect.Value{}, false
	}
	cv := reflect.ValueOf(n)
	if !cv.Type().ConvertibleTo(want) {
		return reflect.Value{}, false
	}
	return cv.Convert(want), true
}
