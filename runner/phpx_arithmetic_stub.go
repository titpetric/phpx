//go:build !phpx

package runner

// phpxArithTypeError refuses no arithmetic untagged.
func phpxArithTypeError(_ string, _, _ any) error { return nil }
