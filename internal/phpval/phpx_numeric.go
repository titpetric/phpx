package phpval

import "strings"

// IsNumericString reports whether s is numeric as php's is_numeric() reads it.
func IsNumericString(s string) bool {
	_, ok := numericString(s)
	return ok
}

// IsIntegerString reports whether s is a numeric string php reads as an int
// without a fractional part or an exponent.
func IsIntegerString(s string) bool {
	isInt, ok := scanNumeric(strings.Trim(s, " \t\n\r\v\f"))
	return ok && isInt
}
