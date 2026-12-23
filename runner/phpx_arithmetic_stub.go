//go:build !phpx

package runner

// phpxArithTypeError refuses no arithmetic untagged.
func phpxArithTypeError(_ string, _, _ any) error { return nil }

// phpxArith applies no leading-numeric warning untagged.
func (rt *Runtime) phpxArith(op string, a, b any) (any, error) {
	return phpArith(op, a, b)
}

// phpxWarnArith raises no leading-numeric warning untagged.
func (rt *Runtime) phpxWarnArith(_ string, _, _ any) {}

// phpxLeadingNumber leaves a non-clean string to the prefix conversion untagged.
func phpxLeadingNumber(_ any) (any, bool) { return nil, false }
