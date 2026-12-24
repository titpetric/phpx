//go:build !phpx

package runner

// phpxSilenceEnter is a no-op on the untagged build.
func (rt *Runtime) phpxSilenceEnter() {}

// phpxSilenceLeave is a no-op on the untagged build.
func (rt *Runtime) phpxSilenceLeave() {}

// PhpxResetSilence is a no-op on the untagged build.
func (rt *Runtime) PhpxResetSilence() {}
