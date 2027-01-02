package expr

import (
	"errors"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// isQuietCall names the language constructs that answer for a value out of
// reach and never raise: isset and empty.
func isQuietCall(name string) bool {
	if i := strings.LastIndexByte(name, '\\'); i >= 0 {
		name = name[i+1:]
	}
	return strings.EqualFold(name, "isset") || strings.EqualFold(name, "empty")
}

// quietOnRefusal turns an error that marks itself Quiet, the refusal of a
// protected or private property, into null: isset() is false and empty() is
// true, as in php. Any other error passes through.
func quietOnRefusal(c closure) closure {
	return func(env *Env) (any, error) {
		v, err := c(env)
		var quiet interface{ Quiet() bool }
		if err != nil && errors.As(err, &quiet) && quiet.Quiet() {
			return nil, nil
		}
		return v, err
	}
}

// phpxQuietMagic brackets an isset() or empty() argument so a property read asks __isset first.
func phpxQuietMagic(c closure) closure {
	return func(env *Env) (any, error) {
		enter, ok := env.Base["__phpx_quiet"].(func(...any) (any, error))
		if !ok {
			return c(env)
		}
		_, _ = enter(true, false)
		defer func() { _, _ = enter(false, false) }()
		return c(env)
	}
}

// phpxQuietTail marks an isset() or empty() argument that ends on one
// property read, dynamic property names included: 1 for isset(), 2 for empty().
func phpxQuietTail(name string, arg model.Expr) int {
	if _, ok := modelutil.UnwrapParenthesized(arg).(*model.PropAccess); !ok {
		return 0
	}
	switch {
	case strings.EqualFold(baseCallName(name), "isset"):
		return 1
	case strings.EqualFold(baseCallName(name), "empty"):
		return 2
	}
	return 0
}

// phpxPlain evaluates an operand with isset()'s quiet flag cleared, as php reads an index key.
func phpxPlain(c closure) closure {
	return func(env *Env) (any, error) {
		hold, ok := env.Base["__phpx_quiet_hold"].(func(...any) (any, error))
		if !ok {
			return c(env)
		}
		state, err := hold()
		if err != nil {
			return nil, err
		}
		defer func() {
			if drop, ok := env.Base["__phpx_quiet_drop"].(func(...any) (any, error)); ok {
				_, _ = drop(state)
			}
		}()
		return c(env)
	}
}

// phpxQuietRead brackets one operand php reads without a warning: the base and key of `??`.
func phpxQuietRead(c closure) closure {
	return func(env *Env) (any, error) {
		enter, ok := env.Base["__phpx_quiet"].(func(...any) (any, error))
		if !ok {
			return c(env)
		}
		_, _ = enter(true, false)
		defer func() { _, _ = enter(false, false) }()
		return c(env)
	}
}

// baseCallName strips the namespace from a call's spelled name.
func baseCallName(name string) string {
	if i := strings.LastIndexByte(name, '\\'); i >= 0 {
		return name[i+1:]
	}
	return name
}

// issetChain answers isset over its arguments left to right, stopping at the
// first null. The arguments are the compiled expressions, so a later one runs
// only when every earlier one answered a value.
func issetChain(args []closure) closure {
	var step func(int) closure
	step = func(i int) closure {
		if i == len(args) {
			return func(*Env) (any, error) { return true, nil }
		}
		next := step(i + 1)
		arg := args[i]
		return func(env *Env) (any, error) {
			v, err := arg(env)
			if err != nil {
				return nil, err
			}
			if v == nil {
				return false, nil
			}
			return next(env)
		}
	}
	return step(0)
}
