package runner

import (
	"github.com/titpetric/phpx/internal/phpval"
)

// phpxArithFast answers + - * / % for two php ints or two php floats, and false for every other shape.
func phpxArithFast(op string, a, b any) (any, bool, error) {
	if x, ok := a.(int64); ok {
		if y, ok := b.(int64); ok {
			switch op {
			case "+":
				return phpval.AddInt(x, y), true, nil
			case "-":
				return phpval.SubInt(x, y), true, nil
			case "*":
				return phpval.MulInt(x, y), true, nil
			case "/":
				if y == 0 {
					return nil, true, &DivisionByZeroError{Message: "Division by zero"}
				}
				return phpval.DivInt(x, y), true, nil
			case "%":
				if y == 0 {
					return nil, true, &DivisionByZeroError{Message: "Modulo by zero"}
				}
				return phpval.BoxInt(x % y), true, nil
			}
		}
	}
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			switch op {
			case "+":
				return x + y, true, nil
			case "-":
				return x - y, true, nil
			case "*":
				return x * y, true, nil
			case "/":
				if y == 0 {
					return nil, true, &DivisionByZeroError{Message: "Division by zero"}
				}
				return x / y, true, nil
			}
		}
	}
	return nil, false, nil
}
