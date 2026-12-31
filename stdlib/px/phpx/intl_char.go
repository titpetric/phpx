//go:build phpx

package phpx

import (
	"unicode"
	"unicode/utf8"

	"github.com/titpetric/phpx/runner"
)

// registerPhpxIntlChar binds php's IntlChar static predicate surface: the
// character tests Filament's lcfirst_preserving_acronyms() and locale helpers
// call, over Go's Unicode tables.
func registerPhpxIntlChar(rt *runner.Runtime) {
	pred := func(fn func(rune) bool) func(any) any {
		return func(v any) any {
			r, ok := intlCharOf(v)
			if !ok {
				return nil
			}
			return fn(r)
		}
	}
	rt.RegisterFunc("IntlChar::isUUppercase", pred(func(r rune) bool {
		return unicode.IsUpper(r) || unicode.Is(unicode.Properties["Other_Uppercase"], r)
	}))
	rt.RegisterFunc("IntlChar::isULowercase", pred(func(r rune) bool {
		return unicode.IsLower(r) || unicode.Is(unicode.Properties["Other_Lowercase"], r)
	}))
	rt.RegisterFunc("IntlChar::isUAlphabetic", pred(func(r rune) bool {
		return unicode.IsLetter(r) || unicode.Is(unicode.Properties["Other_Alphabetic"], r)
	}))
	rt.RegisterFunc("IntlChar::isUWhiteSpace", pred(func(r rune) bool {
		return unicode.IsSpace(r)
	}))
	rt.RegisterFunc("IntlChar::isupper", pred(unicode.IsUpper))
	rt.RegisterFunc("IntlChar::islower", pred(unicode.IsLower))
	rt.RegisterFunc("IntlChar::istitle", pred(unicode.IsTitle))
	rt.RegisterFunc("IntlChar::isalpha", pred(unicode.IsLetter))
	rt.RegisterFunc("IntlChar::isalnum", pred(func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }))
	rt.RegisterFunc("IntlChar::isdigit", pred(unicode.IsDigit))
	rt.RegisterFunc("IntlChar::isxdigit", pred(func(r rune) bool {
		return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
	}))
	rt.RegisterFunc("IntlChar::isspace", pred(unicode.IsSpace))
	rt.RegisterFunc("IntlChar::isblank", pred(func(r rune) bool { return r == '\t' || unicode.Is(unicode.Zs, r) }))
	rt.RegisterFunc("IntlChar::iscntrl", pred(unicode.IsControl))
	rt.RegisterFunc("IntlChar::isgraph", pred(func(r rune) bool { return unicode.IsGraphic(r) && !unicode.IsSpace(r) }))
	rt.RegisterFunc("IntlChar::isprint", pred(unicode.IsPrint))
	rt.RegisterFunc("IntlChar::ispunct", pred(unicode.IsPunct))
	rt.RegisterFunc("IntlChar::isdefined", pred(func(rune) bool { return true }))
	rt.RegisterFunc("IntlChar::ord", func(v any) any {
		r, ok := intlCharOf(v)
		if !ok {
			return nil
		}
		return int64(r)
	})
	rt.RegisterFunc("IntlChar::chr", func(v any) any {
		r, ok := intlCharCode(v)
		if !ok {
			return nil
		}
		return string(r)
	})
	rt.RegisterFunc("IntlChar::tolower", func(v any) any { return intlCharMap(v, unicode.ToLower) })
	rt.RegisterFunc("IntlChar::toupper", func(v any) any { return intlCharMap(v, unicode.ToUpper) })
	rt.RegisterFunc("IntlChar::foldCase", func(v any) any { return intlCharMap(v, unicode.ToLower) })
	rt.RegisterFunc("IntlChar::digit", func(v any, rest ...any) any {
		r, ok := intlCharOf(v)
		if !ok {
			return false
		}
		base := int64(10)
		if len(rest) > 0 {
			if b, ok := rest[0].(int64); ok && b >= 2 && b <= 36 {
				base = b
			}
		}
		var d int64 = -1
		switch {
		case r >= '0' && r <= '9':
			d = int64(r - '0')
		case r >= 'a' && r <= 'z':
			d = int64(r-'a') + 10
		case r >= 'A' && r <= 'Z':
			d = int64(r-'A') + 10
		}
		if d < 0 || d >= base {
			return false
		}
		return d
	})
	rt.RegisterFunc("IntlChar::forDigit", func(digit, base int64) any {
		if base < 2 || base > 36 || digit < 0 || digit >= base {
			return nil
		}
		if digit < 10 {
			return int64('0' + digit)
		}
		return int64('a' + digit - 10)
	})
}

// intlCharCode reads a codepoint from an int or a one-character string.
func intlCharCode(v any) (rune, bool) {
	switch x := v.(type) {
	case nil:
		return 0, true
	case int64:
		if x < 0 || x > 0x10FFFF {
			return 0, false
		}
		return rune(x), true
	case int:
		if x < 0 || x > 0x10FFFF {
			return 0, false
		}
		return rune(x), true
	case string:
		if x == "" || !utf8.ValidString(x) {
			return 0, false
		}
		r, size := utf8.DecodeRuneInString(x)
		if size != len(x) {
			return 0, false
		}
		return r, true
	}
	return 0, false
}

// intlCharOf is intlCharCode for the string-taking predicates, which answer
// null for an int out of range or a multi-character string.
func intlCharOf(v any) (rune, bool) {
	return intlCharCode(v)
}

// intlCharMap applies fn preserving whether the argument was an int or a string.
func intlCharMap(v any, fn func(rune) rune) any {
	r, ok := intlCharCode(v)
	if !ok {
		return nil
	}
	out := fn(r)
	if _, isInt := v.(int64); isInt {
		return int64(out)
	}
	return string(out)
}
