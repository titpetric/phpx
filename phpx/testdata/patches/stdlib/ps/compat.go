// Package compat implements the PHP language surface a script uses
// directly, without any library it calls: functions whose behaviour the
// interpreter fixes, whatever their computed result.
//
// Importing it wires it in, the way a program imports a database/sql
// driver:
//
//	import _ "github.com/titpetric/phpx/stdlib/ps/compat"
//
// stdlib does that for you (see stdlib/imports.go). A host needing a
// different set builds its Runtime without stdlib.
//
// # Output buffering
//
// PHP's ob_* family redirects everything echo would emit into a stack of
// in-memory buffers. Template engines lean on it: rendering to a string is
// "start a buffer, include the compiled template, take the contents".
// MiniTPL\Template::get() builds on exactly that.
//
//	ob_start();
//	include $compiled;
//	$html = ob_get_clean();
//
// ob_start pushes a buffer onto the runtime with runner.PushOutput. The
// capture covers everything that reaches Runtime.Output: echo, inline HTML and
// builtins that emit text directly, such as die() with a message.
//
// A function that reports "no buffer is active" returns false, as PHP does.
// It returns no empty string; the two are distinguishable with ===.
//
// # Regular expressions
//
// PHP's preg_* family is PCRE; Go's regexp is RE2, which cannot express
// backreferences or lookaround. regex.go compiles each pattern with the
// engine that can express it. Both `\1` backreferences and linear-time
// matching are available where they apply.
package ps

import (
	"github.com/titpetric/phpx/runner"
)

// init registers the compatibility area with the runtime's area table.

// RegisterCompat installs symbols into the runtime.
func RegisterCompat(rt *runner.Runtime) {
	registerRegex(rt)
	registerDatetime(rt)
	RegisterBuffers(rt)
}

// RegisterBuffers installs the ob_* output buffering functions.
func RegisterBuffers(rt *runner.Runtime) {
	buffers := newBuffers(rt)
	// A reset between programs drops the levels with the redirections they
	// mirror. A reused runtime answers ob_get_level with the levels this
	// program opened, never a level the last one left.
	rt.OnReset(buffers.reset)
	// A level a program leaves open is flushed at the program's end, as php
	// flushes at request shutdown. Without this a die() inside ob_start()
	// printed nothing.
	rt.OnFinish(buffers.finish)
	phpxRegisterBuffers(rt, buffers)

	// ob_start starts a buffering level; an output callback and chunk size
	// transform the text as the level is flushed or closed.
	rt.RegisterFunc("ob_start", func(rest ...any) bool {
		var handler any
		chunk := 0
		if len(rest) > 0 && rest[0] != nil {
			if _, ok := rt.Callable(rest[0]); ok {
				handler = rest[0]
			}
		}
		if len(rest) > 1 {
			if n, ok := rest[1].(int64); ok && n > 0 {
				chunk = int(n)
			}
		}
		buffers.pushWith(handler, chunk)
		return true
	})
	// ob_get_level returns the number of active output buffers.
	rt.RegisterFunc("ob_get_level", buffers.level)
	// ob_get_contents returns the active buffer's contents without closing it.
	rt.RegisterFunc("ob_get_contents", func() any {
		contents, ok := buffers.contents()
		if !ok {
			return false
		}
		return contents
	})
	// ob_get_clean closes the active buffer and returns its contents.
	rt.RegisterFunc("ob_get_clean", func() any {
		contents, ok := buffers.pop(false)
		if !ok {
			return false
		}
		return contents
	})
	// ob_end_clean closes the active buffer and discards its contents.
	rt.RegisterFunc("ob_end_clean", func() bool {
		return buffers.end(false)
	})
	// ob_end_flush closes the active buffer and writes its contents to the output below it.
	rt.RegisterFunc("ob_end_flush", func() bool {
		return buffers.end(true)
	})
	// ob_get_flush closes the active buffer, writes its contents to the
	// output below it, and returns them.
	rt.RegisterFunc("ob_get_flush", func() any {
		contents, ok := buffers.pop(true)
		if !ok {
			return false
		}
		return contents
	})
}
