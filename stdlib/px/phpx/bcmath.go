//go:build phpx

package phpx

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Bcmath`, registerBcmath)
}

// bcDefaultScale is the scale bcscale() sets and the arithmetic functions use
// when no scale argument is given.
var bcDefaultScale int64

// registerBcmath installs the arbitrary-precision arithmetic of the bcmath
// extension: add, subtract, multiply, divide, modulus, compare, power and
// square root over decimal strings.
func registerBcmath(rt *runner.Runtime) {
	rt.RegisterFunc("bcadd", func(a, b any, scale ...int64) (string, error) {
		return bcAddSub(a, b, scale, 1)
	})
	rt.RegisterFunc("bcsub", func(a, b any, scale ...int64) (string, error) {
		return bcAddSub(a, b, scale, -1)
	})
	rt.RegisterFunc("bcmul", func(a, b any, scale ...int64) (string, error) {
		return bcMul(a, b, scale)
	})
	rt.RegisterFunc("bcdiv", func(a, b any, scale ...int64) (string, error) {
		return bcDiv(a, b, scale)
	})
	rt.RegisterFunc("bcmod", func(a, b any, scale ...int64) (string, error) {
		return bcMod(a, b)
	})
	rt.RegisterFunc("bccomp", func(a, b any, scale ...int64) (int64, error) {
		return bcCmp(a, b, scale)
	})
	rt.RegisterFunc("bcpow", func(a, b any, scale ...int64) (string, error) {
		return bcPow(a, b, scale)
	})
	rt.RegisterFunc("bcsqrt", func(a any, scale ...int64) (string, error) {
		return bcSqrt(a, scale)
	})
	rt.RegisterFunc("bcscale", func(scale ...int64) int64 {
		prev := bcDefaultScale
		if len(scale) > 0 {
			if scale[0] < 0 {
				scale[0] = 0
			}
			bcDefaultScale = scale[0]
		}
		return prev
	})
}

// bcNum is a decimal string as an integer and the number of digits after the
// point, so 1.50 reads as 150 and 2.
type bcNum struct {
	val   *big.Int
	scale int
}

// bcParse reads a bcmath number: an optional sign, digits, an optional
// fraction and an optional exponent. It refuses anything else the way php's
// parser does.
func bcParse(v any) (bcNum, error) {
	s := strings.TrimSpace(phpval.String(v))
	body := s
	sign := 1
	if body != "" && (body[0] == '+' || body[0] == '-') {
		if body[0] == '-' {
			sign = -1
		}
		body = body[1:]
	}
	mantissa, exp := body, 0
	if i := strings.IndexAny(mantissa, "eE"); i >= 0 {
		var n int
		if _, err := fmt.Sscanf(mantissa[i+1:], "%d", &n); err != nil {
			return bcNum{}, fmt.Errorf("bcmath: not well-formed number (%s)", s)
		}
		exp = n
		mantissa = mantissa[:i]
	}
	intPart, fracPart := mantissa, ""
	if i := strings.IndexByte(mantissa, '.'); i >= 0 {
		intPart, fracPart = mantissa[:i], mantissa[i+1:]
	}
	if intPart == "" && fracPart == "" {
		return bcNum{}, fmt.Errorf("bcmath: not well-formed number (%s)", s)
	}
	for _, part := range []string{intPart, fracPart} {
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return bcNum{}, fmt.Errorf("bcmath: not well-formed number (%s)", s)
			}
		}
	}
	digits := strings.TrimLeft(intPart+fracPart, "0")
	if digits == "" {
		digits = "0"
	}
	val := new(big.Int)
	if _, ok := val.SetString(digits, 10); !ok {
		return bcNum{}, fmt.Errorf("bcmath: not well-formed number (%s)", s)
	}
	if sign < 0 {
		val.Neg(val)
	}
	scale := len(fracPart) - exp
	if scale < 0 {
		val.Mul(val, bcPow10(-scale))
		scale = 0
	}
	return bcNum{val: val, scale: scale}, nil
}

// bcPow10 answers 10^n.
func bcPow10(n int) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// bcRescale converts n to the given scale, truncating digits beyond it.
func (n bcNum) bcRescale(scale int) *big.Int {
	v := new(big.Int).Set(n.val)
	switch {
	case n.scale < scale:
		v.Mul(v, bcPow10(scale-n.scale))
	case n.scale > scale:
		v.Quo(v, bcPow10(n.scale-scale))
	}
	return v
}

// bcFormat writes an integer scaled by 10^scale as a decimal string, keeping
// the trailing zeros php keeps.
func bcFormat(v *big.Int, scale int) string {
	s := v.String()
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	for len(s) <= scale {
		s = "0" + s
	}
	if scale > 0 {
		s = s[:len(s)-scale] + "." + s[len(s)-scale:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

// bcScaleArg reads an explicit scale or the default bcscale() set.
func bcScaleArg(scale []int64) int {
	if len(scale) > 0 {
		n := scale[0]
		if n < 0 {
			n = 0
		}
		return int(n)
	}
	if bcDefaultScale < 0 {
		return 0
	}
	return int(bcDefaultScale)
}

// bcAddSub adds a and b, or subtracts b from a when sign is -1.
func bcAddSub(a, b any, scale []int64, sign int) (string, error) {
	x, err := bcParse(a)
	if err != nil {
		return "", err
	}
	y, err := bcParse(b)
	if err != nil {
		return "", err
	}
	target := bcScaleArg(scale)
	out := new(big.Int).Set(x.bcRescale(target))
	if sign < 0 {
		out.Sub(out, y.bcRescale(target))
	} else {
		out.Add(out, y.bcRescale(target))
	}
	return bcFormat(out, target), nil
}

// bcMul multiplies a and b at the given or combined scale.
func bcMul(a, b any, scale []int64) (string, error) {
	x, err := bcParse(a)
	if err != nil {
		return "", err
	}
	y, err := bcParse(b)
	if err != nil {
		return "", err
	}
	target := bcScaleArg(scale)
	out := new(big.Int).Mul(x.val, y.val)
	if x.scale+y.scale > target {
		out.Quo(out, bcPow10(x.scale+y.scale-target))
	} else if x.scale+y.scale < target {
		out.Mul(out, bcPow10(target-x.scale-y.scale))
	}
	return bcFormat(out, target), nil
}

// bcDiv divides a by b at the given or default scale, truncating toward zero.
func bcDiv(a, b any, scale []int64) (string, error) {
	x, err := bcParse(a)
	if err != nil {
		return "", err
	}
	y, err := bcParse(b)
	if err != nil {
		return "", err
	}
	if y.val.Sign() == 0 {
		return "", fmt.Errorf("Division by zero")
	}
	target := bcScaleArg(scale)
	// x / y at target decimals: x * 10^(target + y.scale - x.scale) / y.
	shift := target + y.scale - x.scale
	num := new(big.Int).Set(x.val)
	den := new(big.Int).Set(y.val)
	if shift >= 0 {
		num.Mul(num, bcPow10(shift))
	} else {
		den.Mul(den, bcPow10(-shift))
	}
	out := new(big.Int).Quo(num, den)
	return bcFormat(out, target), nil
}

// bcMod answers the remainder of the integer parts, with the sign of a.
func bcMod(a, b any) (string, error) {
	x, err := bcParse(a)
	if err != nil {
		return "", err
	}
	y, err := bcParse(b)
	if err != nil {
		return "", err
	}
	if y.val.Sign() == 0 {
		return "", fmt.Errorf("Modulo by zero")
	}
	ai := x.bcRescale(0)
	bi := y.bcRescale(0)
	out := new(big.Int).Rem(ai, bi)
	return out.String(), nil
}

// bcCmp compares a and b at the given or combined scale, answering -1, 0 or 1.
func bcCmp(a, b any, scale []int64) (int64, error) {
	x, err := bcParse(a)
	if err != nil {
		return 0, err
	}
	y, err := bcParse(b)
	if err != nil {
		return 0, err
	}
	target := bcScaleArg(scale)
	return int64(x.bcRescale(target).Cmp(y.bcRescale(target))), nil
}

// bcPow raises a to the integer power b at the given or default scale.
func bcPow(a, b any, scale []int64) (string, error) {
	x, err := bcParse(a)
	if err != nil {
		return "", err
	}
	y, err := bcParse(b)
	if err != nil {
		return "", err
	}
	if y.scale != 0 && y.bcRescale(0).Cmp(y.val) != 0 {
		return "", fmt.Errorf("bcpow(): Argument #2 ($exponent) must be an integer")
	}
	exp := y.bcRescale(0)
	if !exp.IsInt64() || exp.Sign() < 0 {
		return "", fmt.Errorf("bcpow(): Argument #2 ($exponent) is too large")
	}
	target := bcScaleArg(scale)
	// (v / 10^s)^e at target decimals = v^e / 10^(e*s - target).
	out := new(big.Int).Exp(x.val, exp, nil)
	divisor := exp.Int64()*int64(x.scale) - int64(target)
	if divisor > 0 {
		out.Quo(out, bcPow10(int(divisor)))
	} else if divisor < 0 {
		out.Mul(out, bcPow10(int(-divisor)))
	}
	return bcFormat(out, target), nil
}

// bcSqrt answers the integer square root of a at the given or default scale.
func bcSqrt(a any, scale []int64) (string, error) {
	x, err := bcParse(a)
	if err != nil {
		return "", err
	}
	if x.val.Sign() < 0 {
		return "", fmt.Errorf("bcsqrt(): Argument #1 ($num) must be greater than or equal to 0")
	}
	target := bcScaleArg(scale)
	// sqrt(v / 10^s) at target decimals = sqrt(v * 10^(2*target - s)) / 10^target.
	radicand := new(big.Int).Set(x.val)
	shift := 2*target - x.scale
	if shift >= 0 {
		radicand.Mul(radicand, bcPow10(shift))
	} else {
		radicand.Quo(radicand, bcPow10(-shift))
	}
	out := new(big.Int).Sqrt(radicand)
	return bcFormat(out, target), nil
}
