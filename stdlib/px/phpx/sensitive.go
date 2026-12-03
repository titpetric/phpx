//go:build phpx

package phpx

import "github.com/titpetric/phpx/runner"

func init() {
	runner.RegisterArea(`Runtime\PX\Sensitive`, registerSensitiveParameter)
}

// SensitiveParameterValue wraps a value php's throwable rendering redacts, as
// the class a `#[\SensitiveParameter]` parameter is replaced with. The value
// reads back through getValue() and prints nowhere else.
type SensitiveParameterValue struct{ value any }

// registerSensitiveParameter installs the SensitiveParameterValue constructor.
func registerSensitiveParameter(rt *runner.Runtime) {
	rt.RegisterConstructor("SensitiveParameterValue", func(value any) *SensitiveParameterValue {
		return &SensitiveParameterValue{value: value}
	})
}

// GetValue answers the wrapped value, as SensitiveParameterValue::getValue().
func (s *SensitiveParameterValue) GetValue() any { return s.value }
