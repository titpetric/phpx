//go:build phpx

package phpx

import (
	"context"
	"fmt"
	"strings"

	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/telemetry"
)

// phpxErrorLevel is php 8's E_ALL. The fork's E_ALL carries the same value; a
// script reads it as the level a fresh process reports at.
const phpxErrorLevel = 30719

func init() {
	runner.RegisterArea(`Runtime\PX\Errors`, registerPhpxErrorHandlers)
}

// phpxErrorHandler is one set_error_handler() registration.
type phpxErrorHandler struct {
	callback any
	levels   int64
}

// phpxErrorNames spells the label php prints ahead of a message, per E_* level.
var phpxErrorNames = map[int64]string{
	1: "Fatal error", 2: "Warning", 4: "Parse error", 8: "Notice",
	16: "Core error", 32: "Core warning", 64: "Compile error", 128: "Compile warning",
	256: "Fatal error", 512: "Warning", 1024: "Notice", 2048: "Strict Standards",
	4096: "Recoverable fatal error", 8192: "Deprecated", 16384: "Deprecated",
}

// registerPhpxErrorHandlers installs the handler stack and the level
// error_reporting() holds. A warning the top handler does not take is printed
// the way php's cli prints one, on the process error stream, unless the level
// leaves it out.
func registerPhpxErrorHandlers(rt *runner.Runtime) {
	var stack []phpxErrorHandler
	rt.PhpxSetErrorLevel(phpxErrorLevel)
	// A program starts with php's empty handler stack and E_ALL level. A runtime
	// reused for the next fixture or request keeps neither the last program's
	// registrations nor its error_reporting().
	rt.OnReset(func() {
		stack = nil
		rt.PhpxResetSilence()
		rt.PhpxSetErrorLevel(phpxErrorLevel)
	})
	rt.RegisterFunc("set_error_handler", func(callback any, levels ...int64) any {
		mask := int64(32767)
		if len(levels) > 0 {
			mask = levels[0]
		}
		var previous any
		if len(stack) > 0 {
			previous = stack[len(stack)-1].callback
		}
		stack = append(stack, phpxErrorHandler{callback: callback, levels: mask})
		return previous
	})
	rt.RegisterFunc("restore_error_handler", func() bool {
		if len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
		return true
	})
	// error_reporting answers the level in force and, given one, sets it. php
	// takes null as "leave it"; a level the call cannot read leaves it too.
	rt.RegisterFunc("error_reporting", func(levels ...any) int64 {
		previous := rt.PhpxErrorLevel()
		if len(levels) > 0 && levels[0] != nil {
			rt.PhpxSetErrorLevel(int64(toInt(levels[0])))
		}
		return previous
	})
	// report hands the message to the top handler when its mask takes the
	// level, and otherwise prints php's cli line for it.
	report := func(level int64, message, file string, line int) {
		if len(stack) > 0 {
			top := stack[len(stack)-1]
			if top.callback != nil && top.levels&level != 0 {
				if call, ok := rt.Callable(top.callback); ok {
					_, _ = call(level, message, file, int64(line))
				}
				return
			}
		}
		name, ok := phpxErrorNames[level]
		if !ok {
			name = "Error"
		}
		// A served request assembles its output into the response body, where
		// a diagnostic belongs only when display_errors asks for it; the trace
		// already carries the error. A cli script with display_errors on gets
		// php's plain display line ahead of the logged one.
		served := telemetry.TraceFromContext(rt.Context()) != nil || phpxWebSAPI(rt.SAPI())
		reporting := rt.PhpxErrorLevel()&level != 0
		if served {
			if reporting && phpxDisplayErrorsOn() {
				fmt.Fprintf(rt.Output(), "<br />\n<b>%s</b>:  %s in <b>%s</b> on line <b>%d</b><br />\n", name, message, file, line)
			}
			return
		} else if reporting && phpxDisplayErrorsOn() {
			fmt.Fprintf(rt.Output(), "%s: %s in %s on line %d\n", name, message, file, line)
		}
		if !reporting {
			return
		}
		fmt.Fprintf(rt.PhpxErrorWriter(), "PHP %s:  %s in %s on line %d\n", name, message, file, line)
	}
	rt.PhpxSetWarningSink(report)
	trigger := func(ctx context.Context, message string, level ...int64) (bool, error) {
		kind := int64(1024)
		if len(level) > 0 {
			kind = level[0]
		}
		file, line := telemetry.SpanSource(ctx)
		if len(stack) == 0 {
			report(kind, message, file, line)
			return true, nil
		}
		top := stack[len(stack)-1]
		if top.callback == nil || top.levels&kind == 0 {
			report(kind, message, file, line)
			return true, nil
		}
		call, ok := rt.Callable(top.callback)
		if !ok {
			report(kind, message, file, line)
			return true, nil
		}
		_, err := call(kind, message, file, int64(line))
		return true, err
	}
	rt.RegisterFunc("trigger_error", trigger)
	rt.RegisterFunc("user_error", trigger)
}

// phpxDisplayErrorsOn reports whether ini display_errors sends diagnostics to
// the script's output. php accepts the usual on spellings and "stdout"; an
// empty value or "0" leaves them logged only.
func phpxDisplayErrorsOn() bool {
	value, ok := phpxIniGet("display_errors")
	if !ok {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "on", "true", "yes", "stdout":
		return true
	}
	return false
}

// phpxWebSAPI reports whether the SAPI name is a served one rather than cli.
func phpxWebSAPI(sapi string) bool {
	return sapi != "" && sapi != "cli"
}
