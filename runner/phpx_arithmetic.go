//go:build phpx

package runner

import (
	"fmt"
	"reflect"

	"github.com/titpetric/phpx/internal/phpval"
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

// phpxArith applies phpArith and raises php's leading-numeric warning once the
// operation succeeds. A string that carries a number followed by trailing junk
// converts through its prefix and warns "A non-numeric value encountered";
// php does not warn when the whole trimmed string is a number, and a refused
// operand raises TypeError before any warning.
func (rt *Runtime) phpxArith(op string, a, b any) (any, error) {
	out, err := phpArith(op, a, b)
	if err != nil {
		return nil, err
	}
	rt.phpxWarnArith(op, a, b)
	return out, nil
}

// phpxWarnArith raises the leading-numeric warning for each string operand php
// converts by its numeric prefix alone.
func (rt *Runtime) phpxWarnArith(_ string, a, b any) {
	if rt.phpxInQuiet() {
		return
	}
	if phpxLeadingNumeric(a) {
		rt.PhpxWarning(2, "A non-numeric value encountered")
	}
	if phpxLeadingNumeric(b) {
		rt.PhpxWarning(2, "A non-numeric value encountered")
	}
}

// phpxLeadingNumeric reports whether v is a string with a numeric prefix that
// is not a complete numeric string, the case php warns about in arithmetic.
func phpxLeadingNumeric(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	if _, clean := phpval.StringNumber(s); clean {
		return false
	}
	prefix, _ := numericPrefix(s)
	return prefix != ""
}

// phpxLeadingNumber converts a string with trailing junk through its numeric
// prefix, keeping php's int/float distinction; a clean numeric string or a
// non-numeric one answers false.
func phpxLeadingNumber(v any) (any, bool) {
	s, ok := v.(string)
	if !ok {
		return nil, false
	}
	if _, clean := phpval.StringNumber(s); clean {
		return nil, false
	}
	prefix, _ := numericPrefix(s)
	if prefix == "" {
		return nil, false
	}
	return phpval.StringNumber(prefix)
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
