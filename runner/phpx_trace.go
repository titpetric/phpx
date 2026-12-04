//go:build phpx

package runner

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// This file builds the trace php records when a throwable is constructed and
// when a call refuses an argument, and refuses an argument whose declared
// parameter type it does not satisfy. The lexer keeps no parameter types or
// attributes in the executing frame, so a trace reads them from the source
// scan of phpx_attributes.go.

// phpxTraceFrame is one entry of getTrace(): the running member, the call site
// that invoked it and the arguments it was called with.
type phpxTraceFrame struct {
	function, class, typ, file string
	line                       int
	args                       []any
}

// PhpxExceptionTrace answers the file, line and frames php records when a
// throwable is constructed. The constructor frames that lead to the synthetic
// Exception::__construct are not part of the trace; the frames that called the
// constructor are, nearest first.
func (rt *Runtime) PhpxExceptionTrace() *model.Array {
	frames, file, line := rt.phpxTraceFrames(true)
	return rt.phpxTraceResult(frames, file, line)
}

// PhpxCallTrace answers the frames at a call php refused, the refused frame
// first, as the TypeError raised for the call carries them.
func (rt *Runtime) PhpxCallTrace() *model.Array {
	frames, _, _ := rt.phpxTraceFrames(false)
	return rt.phpxTraceList(frames)
}

// phpxTraceFrames walks the live frames, nearest first, and answers them
// beside the call site of a throwable's construction.
func (rt *Runtime) phpxTraceFrames(skipConstructors bool) ([]phpxTraceFrame, string, int) {
	top := len(rt.frames) - 1
	file, line := "", 0
	if skipConstructors {
		for top > 0 && phpxIsFrame(rt.frames[top], "__construct", "__phpx_init", "__phpx_throwable_init") {
			file, line = rt.phpxFrameSite(rt.frames[top])
			top--
		}
	}
	frames := make([]phpxTraceFrame, 0, top)
	for i := top; i > 0; i-- {
		frames = append(frames, rt.phpxTraceFrameOf(rt.frames[i]))
	}
	return frames, file, line
}

// phpxFrameSite answers the file and line a frame was called from.
func (rt *Runtime) phpxFrameSite(scope *Scope) (string, int) {
	file := scope.callFile
	if file == "" {
		file = rt.entrypoint
	}
	return file, scope.callLine
}

// phpxIsFrame reports whether a frame runs one of the names.
func phpxIsFrame(scope *Scope, names ...string) bool {
	for _, name := range names {
		if strings.EqualFold(scope.fn, name) {
			return true
		}
	}
	return false
}

// phpxTraceFrameOf renders one running frame as getTrace() reports it.
func (rt *Runtime) phpxTraceFrameOf(scope *Scope) phpxTraceFrame {
	file, line := rt.phpxFrameSite(scope)
	f := phpxTraceFrame{function: scope.fn, file: file, line: line}
	if c, ok := scope.Get("__class__"); ok {
		if s, ok := c.(string); ok {
			f.class = s
		}
	}
	_, hasThis := scope.Get("this")
	if hasThis {
		f.typ = "->"
	} else if f.class != "" {
		f.typ = "::"
	}
	f.args = rt.phpxTraceArgs(scope)
	return f
}

// phpxTraceArgs answers a frame's arguments, wrapping the ones whose declared
// parameter is marked #[\SensitiveParameter] as php redacts them.
func (rt *Runtime) phpxTraceArgs(scope *Scope) []any {
	args := scope.args
	if len(args) == 0 || !rt.phpxTraceWithArgs() {
		return nil
	}
	decl := rt.phpxScopeDecl(scope)
	if decl == nil {
		return args
	}
	class := ""
	if c, ok := scope.Get("__class__"); ok {
		class, _ = c.(string)
	}
	key := phpxParamKey(class, decl.Name)
	out := args
	for i := range args {
		if i >= len(decl.Params) {
			break
		}
		if !phpxHasSensitive(rt.phpxParamNames(decl.Filename, key, i)) {
			continue
		}
		if len(out) == len(args) && &out[0] == &args[0] {
			out = append([]any(nil), args...)
		}
		out[i] = rt.phpxWrapSensitive(args[i])
	}
	return out
}

// phpxHasSensitive reports whether the attribute names hold SensitiveParameter.
func phpxHasSensitive(names []string) bool {
	for _, name := range names {
		if strings.EqualFold(strings.TrimPrefix(name, "\\"), "SensitiveParameter") {
			return true
		}
	}
	return false
}

// phpxWrapSensitive wraps one argument the way php does, through the class the
// stdlib registers; a build without it keeps the value as it is.
func (rt *Runtime) phpxWrapSensitive(v any) any {
	if fn, ok := rt.LookupFunc("__phpx_sensitive_wrap"); ok {
		if f, ok := fn.(func(any) any); ok {
			return f(v)
		}
	}
	return v
}

// phpxTraceWithArgs reports whether getTrace() keeps arguments, which php's
// zend.exception_ignore_args setting turns off.
func (rt *Runtime) phpxTraceWithArgs() bool {
	if fn, ok := rt.LookupFunc("__phpx_exception_ignore_args"); ok {
		if f, ok := fn.(func() bool); ok {
			return !f()
		}
	}
	return true
}

// phpxTraceResult collects the frames as the array getTrace() answers, with
// the construction site beside it.
func (rt *Runtime) phpxTraceResult(frames []phpxTraceFrame, file string, line int) *model.Array {
	out := model.NewArray()
	out.Set("file", file)
	out.Set("line", int64(line))
	out.Set("trace", rt.phpxTraceList(frames))
	return out
}

// phpxTraceList renders the frames as the array getTrace() answers.
func (rt *Runtime) phpxTraceList(frames []phpxTraceFrame) *model.Array {
	trace := model.NewArraySize(len(frames))
	for _, f := range frames {
		entry := model.NewArray()
		if f.file != "" {
			entry.Set("file", f.file)
		}
		if f.line > 0 {
			entry.Set("line", int64(f.line))
		}
		entry.Set("function", f.function)
		if f.class != "" {
			entry.Set("class", f.class)
		}
		if f.typ != "" {
			entry.Set("type", f.typ)
		}
		if f.args != nil {
			args := model.NewArraySize(len(f.args))
			for _, arg := range f.args {
				args.Append(arg)
			}
			entry.Set("args", args)
		}
		trace.Append(entry)
	}
	return trace
}

// PhpxTraceString renders getTraceAsString() from the array getTrace() answers,
// naming each frame's member and its arguments.
func PhpxTraceString(trace any) string {
	arr, _ := trace.(*model.Array)
	var b strings.Builder
	n := 0
	if arr != nil {
		for _, key := range arr.Keys() {
			v, _ := arr.Get(key)
			frame, ok := v.(*model.Array)
			if !ok {
				continue
			}
			file, _ := frame.Get("file")
			line, _ := frame.Get("line")
			fn, _ := frame.Get("function")
			class, _ := frame.Get("class")
			typ, _ := frame.Get("type")
			member := fmt.Sprint(fn)
			if c, ok := class.(string); ok && c != "" {
				member = c + fmt.Sprint(typ) + fmt.Sprint(fn)
			}
			var args []string
			if list, ok := phpxArrayOf(frame.Get); ok {
				list.Range(func(_, arg any) bool {
					args = append(args, phpxTraceArg(arg))
					return true
				})
			}
			fmt.Fprintf(&b, "#%d %s(%v): %s(%s)\n", n, file, line, member, strings.Join(args, ", "))
			n++
		}
	}
	fmt.Fprintf(&b, "#%d {main}", n)
	return b.String()
}

// phpxArrayOf reads the args entry of a trace frame.
func phpxArrayOf(get func(any) (any, bool)) (*model.Array, bool) {
	v, ok := get("args")
	if !ok {
		return nil, false
	}
	arr, ok := v.(*model.Array)
	return arr, ok
}

// phpxTraceArg spells one argument the way php's trace string does.
func phpxTraceArg(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case string:
		if len(x) > 15 {
			return "'" + x[:15] + "...'"
		}
		return "'" + x + "'"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case *model.Array:
		return "Array"
	case *model.Object:
		name := "object"
		if x.Class != nil {
			name = x.Class.Name
		}
		return "Object(" + name + ")"
	}
	if modelutil.IsCollection(v) {
		return "Array"
	}
	return "Object(" + phpClassName(v) + ")"
}

// phpxScopeDecl answers the declaration a running frame belongs to.
func (rt *Runtime) phpxScopeDecl(scope *Scope) *model.FuncDecl {
	if scope.fn == "" {
		return nil
	}
	if c, ok := scope.Get("__class__"); ok {
		if class, ok := c.(string); ok && class != "" {
			if cl, found := rt.lookupClass(class); found {
				if fd, found := lookupPHPMethod(cl, scope.fn); found {
					return fd
				}
			}
		}
	}
	if v, ok := phpxFuncDecls.Load(strings.ToLower(scope.fn)); ok {
		return v.(*model.FuncDecl)
	}
	return nil
}

// phpxParamKey is the source-scan key of a declaration: the short class name
// and the method, or the function's own name.
func phpxParamKey(class, name string) string {
	if class == "" {
		return name
	}
	if i := strings.LastIndexByte(class, '\\'); i >= 0 {
		class = class[i+1:]
	}
	return class + "::" + name
}

// phpxCheckParam refuses the argument php refuses for the parameter's declared
// type: a TypeError naming the call, with the trace of the refused frame.
func (rt *Runtime) phpxCheckParam(decl *model.FuncDecl, p model.Param, pos int, v any, scope *Scope) error {
	if p.Type == "" {
		return nil
	}
	hint := p.Resolved
	if hint == "" {
		hint = p.Type
	}
	if v == nil && p.Default != nil {
		// php reads a null default as an implicit `?Type`, which 8.4
		// deprecates but still accepts: `TestRunner(TestSuiteLoader $loader
		// = null)` is called with null by phpunit's own command.
		if lit, ok := p.Default.(*model.Lit); ok && lit.Value == nil {
			return nil
		}
	}
	if rt.phpxHintAccepts(scope, hint, v) {
		return nil
	}
	name := decl.Name
	if c, ok := scope.Get("__class__"); ok {
		if s, ok := c.(string); ok && s != "" {
			name = s + "::" + decl.Name
		}
	}
	return &TypeError{
		Name: name, Position: pos + 1, Want: p.Type, Got: phpDebugType(v),
		Param: p.Name, Trace: rt.PhpxCallTrace(), File: decl.Filename,
	}
}

// phpxHintAccepts reports whether v satisfies the declared type hint. PHP's
// weak mode coerces between scalars, so every scalar satisfies every scalar
// hint; an array, an object and null do not, and neither does a scalar for a
// class hint.
func (rt *Runtime) phpxHintAccepts(scope *Scope, hint string, v any) bool {
	hint = strings.TrimSpace(hint)
	if hint == "" {
		return true
	}
	if strings.HasPrefix(hint, "?") {
		if v == nil {
			return true
		}
		hint = hint[1:]
	}
	if strings.Contains(hint, "&") && !strings.Contains(hint, "|") {
		for _, part := range strings.Split(hint, "&") {
			if !rt.phpxHintAccepts(scope, part, v) {
				return false
			}
		}
		return true
	}
	if strings.Contains(hint, "|") {
		for _, part := range strings.Split(hint, "|") {
			if rt.phpxHintAccepts(scope, part, v) {
				return true
			}
		}
		return false
	}
	lower := strings.ToLower(hint)
	switch lower {
	case "mixed":
		return true
	case "null":
		return v == nil
	case "void", "never":
		return false
	}
	if v == nil {
		return false
	}
	switch lower {
	case "array":
		return phpxIsArrayValue(v)
	case "iterable":
		return phpxIsArrayValue(v) || phpInstanceOf(v, "Traversable")
	case "callable":
		_, ok := rt.Callable(v)
		return ok
	case "object":
		return phpxIsObjectValue(v)
	case "string":
		switch v.(type) {
		case string, []byte:
			return true
		}
		return phpxIsScalarValue(v) || phpInstanceOf(v, "Stringable")
	case "int", "float", "bool":
		return phpxIsScalarValue(v)
	case "false":
		b, ok := v.(bool)
		return ok && !b
	case "true":
		b, ok := v.(bool)
		return ok && b
	}
	name := strings.TrimPrefix(hint, "\\")
	switch lower {
	case "self", "static":
		class, _ := scope.Get("__class__")
		if s, ok := class.(string); ok && s != "" {
			name = s
		}
	case "parent":
		if class, ok := scope.Get("__class__"); ok {
			if s, ok := class.(string); ok {
				if parent := rt.phpxParentScope(s); parent != "" {
					name = parent
				}
			}
		}
	}
	// A name the script does not declare belongs to a host binding (DOMNode,
	// DateTimeImmutable, or a throwable php defines): the host built the value
	// and only it knows the hierarchy, so the value is accepted.
	if _, ok := rt.lookupClass(name); !ok {
		if _, ok := rt.lookupInterface(name); !ok {
			return true
		}
	}
	return phpInstanceOf(v, name)
}

// phpxIsScalarValue reports a value php calls scalar: null is not.
func phpxIsScalarValue(v any) bool {
	switch v.(type) {
	case bool, int, int64, float64, string, []byte:
		return true
	}
	return false
}

// phpxIsArrayValue reports php's array, in either shape a value takes.
func phpxIsArrayValue(v any) bool {
	if _, ok := v.(*model.Array); ok {
		return true
	}
	return modelutil.IsCollection(v)
}

// phpxIsObjectValue reports a value php calls object.
func phpxIsObjectValue(v any) bool {
	switch v.(type) {
	case nil, bool, int, int64, float64, string, []byte, *model.Array:
		return false
	}
	return !modelutil.IsCollection(v)
}
