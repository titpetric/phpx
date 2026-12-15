package runner

import (
	"io"
	"os"
)

// PhpxSetWarningSink installs the receiver of PhpxWarning for this runtime.
func (rt *Runtime) PhpxSetWarningSink(sink func(level int64, message, file string, line int)) {
	rt.phpxSink = sink
}

// PhpxWarning raises a warning of the given E_* level at the statement the
// script is running.
func (rt *Runtime) PhpxWarning(level int64, message string) {
	if rt.phpxSink != nil {
		rt.phpxSink(level, message, rt.currentSourceFile(), rt.currentSourceLine())
	}
}

// PhpxErrorLevel answers the level error_reporting() holds.
func (rt *Runtime) PhpxErrorLevel() int64 {
	return rt.phpxErrorLevel
}

// PhpxSetErrorLevel sets the level error_reporting() holds and answers.
func (rt *Runtime) PhpxSetErrorLevel(level int64) {
	rt.phpxErrorLevel = level
}

// PhpxErrorWriter answers where a warning no handler takes is printed.
func (rt *Runtime) PhpxErrorWriter() io.Writer {
	if rt.phpxErrorOut != nil {
		return rt.phpxErrorOut
	}
	return os.Stderr
}

// PhpxSetErrorWriter installs the stream a printed warning goes to.
func (rt *Runtime) PhpxSetErrorWriter(w io.Writer) {
	rt.phpxErrorOut = w
}
