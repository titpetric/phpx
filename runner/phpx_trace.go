//go:build phpx

package runner

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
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
	if top < 0 {
		// The bytecode engine reports no interpreter frame, and a refused call
		// there still builds a trace: an empty one, never a negative capacity.
		top = 0
	}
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
		// php keeps a line beside every frame that names a file; a frame whose
		// call site is unknown reports 0 rather than leaving the key out, which
		// Symfony's error renderer reads as a null int.
		if f.file != "" || f.line > 0 {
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
// type: a TypeError naming the call, with the trace of the refused frame. It
// answers the value a weak-mode call binds, which php coerces to the hint.
func (rt *Runtime) phpxCheckParam(decl *model.FuncDecl, p model.Param, pos int, v any, scope *Scope) (any, error) {
	if p.Type == "" {
		return v, nil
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
			return v, nil
		}
	}
	// A value already carrying the parameter's own canonical type binds
	// unchanged. The check costs a type switch; the general path below parses
	// the hint and boxes the value again on every call, which is a coercion
	// per typed argument per call. See phpxScalarValue.
	switch hint {
	case "int":
		if _, ok := v.(int64); ok {
			return v, nil
		}
	case "float":
		if _, ok := v.(float64); ok {
			return v, nil
		}
	case "string":
		if _, ok := v.(string); ok {
			return v, nil
		}
	case "bool":
		if _, ok := v.(bool); ok {
			return v, nil
		}
	}
	if !rt.phpxHintAccepts(scope, hint, v) {
		return nil, rt.phpxParamTypeError(decl, p, pos, v, scope)
	}
	return rt.phpxCoerceParam(scope, hint, v), nil
}

// phpxParamTypeError builds the TypeError php raises for a refused argument.
func (rt *Runtime) phpxParamTypeError(decl *model.FuncDecl, p model.Param, pos int, v any, scope *Scope) error {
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

// phpxCoerceParam answers the value a weak-mode call binds for a scalar hint,
// the way php converts an accepted argument. A hint that names anything else,
// or a value already of the wanted type, passes through unchanged.
func (rt *Runtime) phpxCoerceParam(scope *Scope, hint string, v any) any {
	if v == nil {
		return v
	}
	hint = strings.TrimSpace(hint)
	if strings.HasPrefix(hint, "?") {
		hint = hint[1:]
	}
	if strings.Contains(hint, "&") {
		return v
	}
	if strings.Contains(hint, "|") {
		var parts []string
		for _, part := range strings.Split(hint, "|") {
			part = strings.ToLower(strings.TrimSpace(part))
			// php keeps the value when its own type is a member of the union:
			// a scalar member of the value's own type, or a class or an
			// interface the value satisfies.
			if phpxScalarExact(part, v) {
				return v
			}
			switch part {
			case "int", "float", "string", "bool", "true", "false", "null":
			default:
				if rt.phpxHintAccepts(scope, part, v) {
					return v
				}
			}
			parts = append(parts, part)
		}
		// Then int, float, string and bool, in php's order of preference. int
		// and float first take a conversion that loses nothing, then int takes
		// one that does, and string and bool follow.
		for _, want := range []string{"int", "float"} {
			for _, part := range parts {
				if part == want && phpxScalarLossless(want, v) {
					return phpxScalarValue(want, v)
				}
			}
		}
		for _, part := range parts {
			if part == "int" && phpxScalarAccepted("int", v) {
				return phpxScalarValue("int", v)
			}
		}
		for _, want := range []string{"string", "bool"} {
			for _, part := range parts {
				if part == want && phpxScalarAccepted(want, v) {
					return phpxScalarValue(want, v)
				}
			}
		}
		return v
	}
	hint = strings.ToLower(hint)
	switch hint {
	case "int", "float", "string", "bool":
		if phpxScalarAccepted(hint, v) {
			return phpxScalarValue(hint, v)
		}
	}
	return v
}

// phpxScalarLossless reports a conversion that keeps the value's meaning, which
// is the one php picks first among a union's scalar members.
func phpxScalarLossless(name string, v any) bool {
	switch name {
	case "int":
		switch x := v.(type) {
		case int, int64:
			return true
		case float64:
			return x == math.Trunc(x) && !math.IsInf(x, 0) && !math.IsNaN(x)
		case string:
			return phpval.IsIntegerString(x)
		case []byte:
			return phpval.IsIntegerString(string(x))
		case bool:
			return true
		}
		return false
	case "float":
		switch x := v.(type) {
		case float64:
			return true
		case int, int64, bool:
			return true
		case string:
			return phpval.IsNumericString(x)
		case []byte:
			return phpval.IsNumericString(string(x))
		}
		return false
	}
	return phpxScalarAccepted(name, v)
}

// phpxScalarExact reports a value whose own type is the named one.
func phpxScalarExact(name string, v any) bool {
	switch name {
	case "int":
		switch v.(type) {
		case int, int64:
			return true
		}
	case "float":
		_, ok := v.(float64)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "bool":
		_, ok := v.(bool)
		return ok
	case "true", "false":
		b, ok := v.(bool)
		return ok && b == (name == "true")
	}
	return false
}

// phpxScalarAccepted reports whether php converts v for the named scalar in a
// weak-mode call: a scalar, and a string only numeric for int or float, and
// only a Stringable object for string.
func phpxScalarAccepted(name string, v any) bool {
	switch name {
	case "string":
		if phpxIsArrayValue(v) {
			return false
		}
		if phpxIsScalarValue(v) {
			return true
		}
		_, err := phpval.StringContext(v)
		return err == nil
	case "int", "float":
		switch x := v.(type) {
		case string:
			return phpval.IsNumericString(x)
		case []byte:
			return phpval.IsNumericString(string(x))
		}
		return phpxIsScalarValue(v)
	case "bool":
		return phpxIsScalarValue(v)
	}
	return false
}

// phpxScalarValue converts a value phpxScalarAccepted accepted.
func phpxScalarValue(name string, v any) any {
	switch name {
	case "string":
		if s, ok := v.(string); ok {
			return s
		}
		if b, ok := v.([]byte); ok {
			return string(b)
		}
		if s, err := phpval.StringContext(v); err == nil {
			return s
		}
		return phpString(v)
	case "int":
		return toInt(v)
	case "float":
		return toFloat(v)
	case "bool":
		return phpTruthy(v)
	}
	return v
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
		return phpxScalarAccepted("string", v)
	case "int", "float":
		return phpxScalarAccepted(lower, v)
	case "bool":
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
	if c, ok := rt.lookupClass(name); ok {
		// class_alias registered the alias under its own name with the
		// original class's declaration, so the check runs against that class:
		// hoa/compiler names a typed parameter with the alias its library
		// declares.
		name = c.Name
	} else if _, ok := rt.lookupInterface(name); !ok {
		return true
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
