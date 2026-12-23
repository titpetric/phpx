//go:build phpx

package runner

import (
	"fmt"
	"reflect"

	"github.com/titpetric/phpx/modelutil"
)

// phpxArithTypeError refuses arithmetic over an operand php 8 cannot convert
// to a number: a non-numeric string, an array or an object. php raises
// TypeError naming the two operand types, while a leading-numeric string and
// a bool or null still convert.
func phpxArithTypeError(op string, a, b any) error {
	if phpxArithOperandOK(a) && phpxArithOperandOK(b) {
		return nil
	}
	return &OperandError{Message: fmt.Sprintf("Unsupported operand types: %s %s %s", phpDebugType(a), op, phpDebugType(b))}
}

// phpxArithOperandOK reports whether v is a value php 8 arithmetic converts.
func phpxArithOperandOK(v any) bool {
	switch v.(type) {
	case nil, bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return true
	case string:
		prefix, _ := numericPrefix(v.(string))
		return prefix != ""
	}
	if widened, ok := modelutil.GoWiden(v); ok {
		switch widened.(type) {
		case int64, float64:
			return true
		}
	}
	// A named Go numeric type (time.Month, time.Duration) is an integer
	// wearing a name and counts as its value, as the arithmetic coercion does.
	switch reflect.ValueOf(v).Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}
