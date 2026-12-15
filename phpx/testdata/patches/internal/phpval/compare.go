package phpval

import (
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// identityCompared marks a value php compares by identity, so two distinct closures are never equal under ==.
type identityCompared interface{ PhpIdentityCompared() }

// Compare is PHP 8's <=>, which sort() and rsort() order by, answering -1, 0 or
// 1. Its rules in order:
//
//	arrays          the shorter is smaller, an array beats any scalar
//	array vs bool   the array's emptiness is the truth value; both read as bool
//	null vs string  the null becomes "", both compare as strings
//	bool or null    Compare casts both sides to bool
//	instances       the same class compares property by property
//	numbers         a number and a numeric string compare numerically
//	anything else   Compare casts both sides to string, compared bytewise.
func Compare(x, y any) int { return compare(x, y, &compareState{}) }

// compareTrackDepth is the nesting level at which Compare starts remembering
// the pairs it entered. A cycle repeats a pair, so a shallower comparison
// cannot recurse; below the threshold the map is never allocated and a sort
// pays nothing for the guard.
const compareTrackDepth = 8

// comparePair is one container pair on the comparison's path.
type comparePair struct{ x, y any }

// compareState is the path one comparison took: its depth and, past the
// threshold, the container pairs it is inside.
type compareState struct {
	depth int
	pairs map[comparePair]struct{}
}

// enter descends into the pair x/y, panicking with php's Error when the pair is
// already on the path, which is how PHP answers a recursive dependency.
func (st *compareState) enter(x, y any) (*compareState, func()) {
	next := &compareState{depth: st.depth + 1, pairs: st.pairs}
	if next.depth < compareTrackDepth {
		return next, nil
	}
	if next.pairs == nil {
		next.pairs = map[comparePair]struct{}{}
	}
	pair := comparePair{x: x, y: y}
	if _, seen := next.pairs[pair]; seen {
		panic(&RecursiveDependencyError{})
	}
	next.pairs[pair] = struct{}{}
	return next, func() { delete(next.pairs, pair) }
}

// compare is Compare's body, carrying the path.
func compare(x, y any, st *compareState) int {
	xa, xIsArray := comparableArray(x)
	ya, yIsArray := comparableArray(y)
	switch {
	case xIsArray && yIsArray:
		return compareArrays(xa, ya, st)
	case xIsArray:
		// `[] == false` and `[1] == true`: a bool or a null on the other side
		// takes the pair into the bool domain, where an array is its own
		// emptiness. An instance is greater than any array, and every other
		// value is smaller.
		if isBoolish(y) {
			return compareBools(xa.Len() > 0, toBool(y))
		}
		return isObject(y, -1)
	case yIsArray:
		if isBoolish(x) {
			return compareBools(toBool(x), ya.Len() > 0)
		}
		return isObject(x, 1)
	}

	// The null/string pair is the one pairing PHP does not decide on
	// truthiness: the null becomes "" and null is less than "a" but equal to "".
	if x == nil {
		if s, ok := y.(string); ok {
			return strings.Compare("", s)
		}
	}
	if y == nil {
		if s, ok := x.(string); ok {
			return strings.Compare(s, "")
		}
	}
	if isBoolish(x) || isBoolish(y) {
		return compareBools(toBool(x), toBool(y))
	}

	// phpx: a host value orders itself against another (dates).
	if r, ok := hostCompare(x, y); ok {
		return r
	}
	xo, xIsObject := x.(*model.Object)
	yo, yIsObject := y.(*model.Object)
	switch {
	case xIsObject && yIsObject:
		return compareObjects(xo, yo, st)
	case xIsObject:
		// phpx: an instance with __toString compares as its string to a string.
		if ys, ok := y.(string); ok && xo.Class != nil && xo.Class.Stringer != nil {
			if xs, err := xo.Class.Stringer(xo); err == nil {
				return strings.Compare(xs, ys)
			}
		}
		return 1
	case yIsObject:
		if xs, ok := x.(string); ok && yo.Class != nil && yo.Class.Stringer != nil {
			if ys, err := yo.Class.Stringer(yo); err == nil {
				return strings.Compare(xs, ys)
			}
		}
		return -1
	}

	xn, xIsNum := phpNumeric(x)
	yn, yIsNum := phpNumeric(y)
	if xIsNum && yIsNum {
		return compareNumbers(xn, yn)
	}
	// An identity-compared value is equal only to itself. php answers
	// `$a == $b` false for two distinct closures, and `<=>` 1.
	if r, handled := compareIdentity(x, y); handled {
		return r
	}
	return strings.Compare(String(x), String(y))
}

// comparableArray returns an *Array when v is an array or Go collection.
func comparableArray(v any) (*model.Array, bool) {
	switch x := v.(type) {
	case *model.Array:
		return x, x != nil
	case nil, bool, int, int64, float64, string:
		// The values a sort sees most of the time, answered before
		// modelutil.IsCollection calls reflect.
		return nil, false
	}
	if modelutil.IsCollection(v) {
		return modelutil.ToArray(v), true
	}
	return nil, false
}

// compareArrays orders two arrays by length, then by the left array's keys.
func compareArrays(x, y *model.Array, st *compareState) int {
	st, leave := st.enter(x, y)
	if leave != nil {
		defer leave()
	}
	if x.Len() != y.Len() {
		return compareBools(x.Len() > y.Len(), y.Len() > x.Len())
	}
	result := 0
	x.Range(func(key, val any) bool {
		other, ok := y.Get(key)
		if !ok {
			result = 1
			return false
		}
		result = compare(val, other, st)
		return result == 0
	})
	return result
}

// isObject answers side when v is an instance and its negation otherwise.
func isObject(v any, side int) int {
	if _, ok := v.(*model.Object); ok {
		return side
	}
	return -side
}

// compareObjects orders two instances by class then property, answering 1 for two classes.
func compareObjects(x, y *model.Object, st *compareState) int {
	if x == y {
		return 0
	}
	if x.Class == nil || y.Class == nil {
		return 1
	}
	if x.Class != y.Class && !strings.EqualFold(x.Class.Name, y.Class.Name) {
		return 1
	}
	st, leave := st.enter(x, y)
	if leave != nil {
		defer leave()
	}
	if x.Len() != y.Len() {
		return compareBools(x.Len() > y.Len(), y.Len() > x.Len())
	}
	result := 0
	x.Range(func(name string, val any) bool {
		other, ok := y.Prop(name)
		if !ok {
			result = 1
			return false
		}
		result = compare(val, other, st)
		return result == 0
	})
	return result
}

// compareIdentity settles a pair php compares by identity; handled is false for every other pair.
func compareIdentity(x, y any) (int, bool) {
	if _, ok := x.(identityCompared); !ok {
		// The common scalar pair answers here, before a second assertion.
		return 0, false
	}
	if _, ok := y.(identityCompared); !ok {
		// Instance against a value: php orders the instance either way, and
		// the pair is never equal.
		return 1, true
	}
	if reflect.TypeOf(x) == reflect.TypeOf(y) {
		if vx, vy := reflect.ValueOf(x), reflect.ValueOf(y); vx.Kind() == reflect.Ptr && vx.Pointer() == vy.Pointer() {
			return 0, true
		}
	}
	return 1, true
}

// isBoolish reports whether v is nil or a bool, which drags a comparison into the bool domain.
func isBoolish(v any) bool {
	if v == nil {
		return true
	}
	_, ok := v.(bool)
	return ok
}

// toBool is PHP's truthiness: empty strings, 0 and 0.0 are false.
func toBool(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "0"
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	default:
		return true
	}
}

func compareBools(x, y bool) int {
	switch {
	case x == y:
		return 0
	case y:
		return -1
	default:
		return 1
	}
}

// phpNum is PHP's numeric domain: int64 when it fits, float64 otherwise.
type phpNum struct {
	i       int64
	f       float64
	isInt   bool
	text    string // source text, for a value read out of a string
	intText bool   // that text spells a plain integer
}

func (n phpNum) float() float64 {
	if n.isInt {
		return float64(n.i)
	}
	return n.f
}

// phpNumeric returns v as a number, counting a numeric string too.
func phpNumeric(v any) (phpNum, bool) {
	switch x := v.(type) {
	case int:
		return phpNum{i: int64(x), isInt: true}, true
	case int64:
		return phpNum{i: x, isInt: true}, true
	case float64:
		return phpNum{f: x}, true
	case string:
		return numericString(x)
	}
	// A typed go value compares as the number it holds: int8(1) < 2 reads one
	// number against another, and the width decides nothing about the order.
	if widened, ok := modelutil.GoWiden(v); ok {
		return phpNumeric(widened)
	}
	return phpNum{}, false
}

// numericString reads s as PHP's is_numeric_string does, rejecting hex floats, Inf and NaN.
func numericString(s string) (phpNum, bool) {
	text := strings.Trim(s, " \t\n\r\v\f")
	isInt, ok := scanNumeric(text)
	if !ok {
		return phpNum{}, false
	}
	if isInt {
		if i, err := strconv.ParseInt(text, 10, 64); err == nil {
			return phpNum{i: i, isInt: true, text: text, intText: true}, true
		}
		f, _ := strconv.ParseFloat(text, 64)
		return phpNum{f: f, text: text, intText: true}, true
	}
	// An exponent out of float64's range returns ±Inf with ErrRange, which is
	// the value PHP reads for "1e400" too.
	f, err := strconv.ParseFloat(text, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return phpNum{}, false
	}
	return phpNum{f: f, text: text}, true
}

// scanNumeric reports whether s is a PHP numeric literal and a plain integer.
func scanNumeric(s string) (isInt, ok bool) {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for ; i < len(s) && isDigit(s[i]); i++ {
		digits++
	}
	isInt = true
	if i < len(s) && s[i] == '.' {
		isInt = false
		for i++; i < len(s) && isDigit(s[i]); i++ {
			digits++
		}
	}
	if digits == 0 {
		return false, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		isInt = false
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exponent := 0
		for ; i < len(s) && isDigit(s[i]); i++ {
			exponent++
		}
		if exponent == 0 {
			return false, false
		}
	}
	return isInt, i == len(s)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// compareNumbers compares two values from the numeric domain, keeping int64 precision for ids.
func compareNumbers(x, y phpNum) int {
	if x.isInt && y.isInt {
		return compareBools(x.i > y.i, y.i > x.i)
	}
	xf, yf := x.float(), y.float()
	if xf != yf {
		return compareBools(xf > yf, yf > xf)
	}
	// Equal as float64 is not always equal to PHP: two integer strings past
	// int64, and two exponents past float64, round to the same value, and PHP
	// compares their digits instead. It only does so for two strings and
	// "9223372036854775808" stays equal to the int 9223372036854775807, and
	// only for two integers and "1e20" stays equal to "100000000000000000000".
	if x.text == "" || y.text == "" {
		return 0
	}
	if (x.intText && y.intText && !(x.isInt && y.isInt)) || math.IsInf(xf, 0) {
		return strings.Compare(x.text, y.text)
	}
	return 0
}
