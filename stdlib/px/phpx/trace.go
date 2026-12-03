//go:build phpx

package phpx

import "github.com/titpetric/phpx/runner"

func init() {
	runner.RegisterArea(`Runtime\PX\Trace`, registerPhpxTrace)
}

// registerPhpxTrace installs what the throwable prelude calls: the trace and
// construction site php records, its string rendering, the wrapper a sensitive
// argument is redacted to, and the ini question that turns arguments off.
func registerPhpxTrace(rt *runner.Runtime) {
	rt.RegisterFunc("__phpx_throwable_init", func() any { return rt.PhpxExceptionTrace() })
	rt.RegisterFunc("__phpx_trace_string", func(trace any) string { return runner.PhpxTraceString(trace) })
	rt.RegisterFunc("__phpx_sensitive_wrap", func(v any) any { return &SensitiveParameterValue{value: v} })
	rt.RegisterFunc("__phpx_exception_ignore_args", func() bool {
		value, ok := phpxIniGet("zend.exception_ignore_args")
		return ok && value != "0" && value != ""
	})
}
