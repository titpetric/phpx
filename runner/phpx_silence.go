//go:build phpx

package runner

// phpxSilenceLevel is the error level php 8 leaves in force inside `@expr`:
// E_ERROR | E_PARSE | E_CORE_ERROR | E_COMPILE_ERROR | E_USER_ERROR |
// E_RECOVERABLE_ERROR. Warnings and notices fall outside it, so an unhandled
// diagnostic is not printed while a custom handler is still called and reads
// error_reporting() as this level.
const phpxSilenceLevel int64 = 4437

// phpxSilenceEnter saves the error level in force and lowers it to the fatal
// levels for the duration of an @ expression.
func (rt *Runtime) phpxSilenceEnter() {
	rt.phpxSilence = append(rt.phpxSilence, rt.PhpxErrorLevel())
	rt.PhpxSetErrorLevel(phpxSilenceLevel)
}

// phpxSilenceLeave restores the level saved by the matching enter.
func (rt *Runtime) phpxSilenceLeave() {
	n := len(rt.phpxSilence)
	if n == 0 {
		return
	}
	level := rt.phpxSilence[n-1]
	rt.phpxSilence = rt.phpxSilence[:n-1]
	rt.PhpxSetErrorLevel(level)
}

// PhpxResetSilence drops the levels an aborted program left in flight, so a
// reused runtime starts with php's full level again.
func (rt *Runtime) PhpxResetSilence() {
	rt.phpxSilence = rt.phpxSilence[:0]
}
