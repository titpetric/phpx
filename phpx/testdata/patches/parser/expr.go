package parser

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

// binPrec ranks the binary operators, loosest first, as PHP 8 binds them.
var binPrec = map[string]int{
	"||": 1, "&&": 2,
	"|": 3, "^": 4, "&": 5,
	"==": 6, "!=": 6, "<>": 6, "===": 6, "!==": 6, "<=>": 6,
	"<": 7, "<=": 7, ">": 7, ">=": 7,
	".":  8,
	"<<": 9, ">>": 9,
	"+": 10, "-": 10,
	"*": 11, "/": 11, "%": 11,
}

func (p *parser) parseExpr() (model.Expr, error) {
	left, err := p.parseAssign()
	if err != nil || logicalLevel(p.cur()) < 0 {
		return left, err
	}
	return p.parseLogical(left, 0)
}

// logicalLevel ranks or, xor and conjunction below assignment, answering -1 for another token.
func logicalLevel(t token) int {
	if t.kind != tIdent {
		return -1
	}
	switch strings.ToLower(t.val) {
	case "or":
		return 0
	case "xor":
		return 1
	case "and":
		return 2
	}
	return -1
}

// parseLogical folds `or`, `xor` and `and` onto left, each left associative.
// They bind looser than assignment, so `$ok = f() or die()` assigns first and
// then tests the call. Only the levels from min up are taken.
func (p *parser) parseLogical(left model.Expr, min int) (model.Expr, error) {
	for {
		level := logicalLevel(p.cur())
		if level < min {
			return left, nil
		}
		op := strings.ToLower(p.next().val)
		right, err := p.parseAssign()
		if err != nil {
			return nil, err
		}
		if logicalLevel(p.cur()) > level {
			if right, err = p.parseLogical(right, level+1); err != nil {
				return nil, err
			}
		}
		left = p.newBinary(op, left, right)
	}
}

// parseAssign parses assignment as an expression that binds right over an lvalue.
func (p *parser) parseAssign() (model.Expr, error) {
	left, err := p.parseTernary()
	if err != nil {
		return nil, err
	}
	if call, ok := left.(*model.Call); ok && call.Name == phpxVarVarGet && p.cur().kind == tOp && isAssignOp(p.cur().val) {
		return p.phpxAssignVarVar(call)
	}
	if call, ok := left.(*model.Call); ok && call.Name == "__phpx_static_prop" && len(call.Args) == 2 && p.cur().kind == tOp && isAssignOp(p.cur().val) {
		return p.phpxAssignStaticProp(call)
	}
	if t := p.cur(); t.kind == tOp && isAssignOp(t.val) && isLValue(left) {
		op := p.next().val
		// `$a = &f()` / `$a = &$b`: PHP's assign-by-reference spelling. The
		// parser keeps the marker as a Ref node (bind stays by value); consuming it
		// here reaches the forms the unary parser's tVar guard cannot. The go
		// runtime reads the same `&` as the address-of operator.
		byRef := op == "=" && p.isOp("&") && !p.goRuntime
		if byRef {
			p.next()
		}
		right, err := p.parseAssign()
		if err != nil {
			return nil, err
		}
		if byRef {
			if _, ok := right.(*model.Ref); !ok {
				right = &model.Ref{X: right}
			}
		}
		if _, isArr := left.(*model.ArrayLit); isArr && op == "=" {
			return phpxDestructure(left, right, t.line)
		}
		return p.assignExpr(left, op, right, t.line)
	}
	return left, nil
}

// assignExpr builds the assignment of op. `$a ??= b` assigns `$a ?? b`, and b
// is read only while $a is unset or null; both engines resolve the target's
// base and key once. An append target, `$a[] ??= b`, is a parse error.
func (p *parser) assignExpr(target model.Expr, op string, value model.Expr, line int) (model.Expr, error) {
	if op != "??=" {
		return p.newAssignExpr(target, op, value, line), nil
	}
	if index, ok := modelutil.UnwrapParenthesized(target).(*model.Index); ok && index.Index == nil {
		return nil, fmt.Errorf("line %d: ??= reads its target and [] cannot be read", line)
	}
	co := &model.Coalesce{Left: target, Right: value, Assign: true}
	return p.newAssignExpr(target, "=", co, line), nil
}

// isLValue reports whether an assignment may target e.
func isLValue(e model.Expr) bool {
	switch modelutil.UnwrapParenthesized(e).(type) {
	case *model.Var, *model.Index, *model.PropAccess, *model.StaticProp, *model.ListExpr, *model.ArrayLit, *model.Deref:
		return true
	}
	return false
}

// parseCoalesce parses `a ?? b`. It is right associative, so `a ?? b ?? c` is
// `a ?? (b ?? c)`, and binds tighter than the ternary and looser than `||`.
func (p *parser) parseCoalesce() (model.Expr, error) {
	left, err := p.parseBinary(1)
	if err != nil {
		return nil, err
	}
	if !p.isOp("??") {
		return left, nil
	}
	p.next()
	right, err := p.parseCoalesce()
	if err != nil {
		return nil, err
	}
	// `$a ?? $a = f()`: the assignment binds to the variable on its left, and
	// to the right operand of a binary operator.
	if t := p.cur(); t.kind == tOp && isAssignOp(t.val) && isLValue(right) {
		p.next()
		value, err := p.parseAssign()
		if err != nil {
			return nil, err
		}
		if right, err = p.assignExpr(right, t.val, value, t.line); err != nil {
			return nil, err
		}
	}
	return &model.Coalesce{Left: left, Right: right}, nil
}

func (p *parser) parseTernary() (model.Expr, error) {
	cond, err := p.parseCoalesce()
	if err != nil {
		return nil, err
	}
	if p.isOp("?") {
		p.next()
		// The shorthand `a ?: b` leaves Then nil: the value the condition
		// produced is the value the expression answers, and php evaluates it
		// once. A Then that repeats Cond would run any side effect twice.
		var then model.Expr
		if !p.isOp(":") {
			then, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
		}
		if err := p.eatOp(":"); err != nil {
			return nil, err
		}
		els, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &model.Ternary{Cond: cond, Then: then, Else: els}, nil
	}
	return cond, nil
}

func (p *parser) parseBinary(minPrec int) (model.Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.cur()
		if t.kind != tOp {
			break
		}
		prec, ok := binPrec[t.val]
		if !ok || prec < minPrec {
			break
		}
		op := p.next().val
		if p.goRuntime && (op == "===" || op == "!==") {
			return nil, fmt.Errorf("line %d: the go runtime compares with == and !=, not %s", t.line, op)
		}
		right, err := p.parseBinary(prec + 1)
		if err != nil {
			return nil, err
		}
		// PHP binds an assignment tighter than the comparison to its left and
		// `false !== $pos = strrpos($s, "\\")` assigns and then compares. The
		// operand parser cannot see this (it stops at the operator) and the
		// fold here puts the assignment onto the right operand.
		if t := p.cur(); t.kind == tOp && isAssignOp(t.val) && isLValue(right) {
			p.next()
			byRef := t.val == "=" && p.isOp("&")
			if byRef {
				p.next()
			}
			value, err := p.parseAssign()
			if err != nil {
				return nil, err
			}
			if byRef {
				if _, ok := value.(*model.Ref); !ok {
					value = &model.Ref{X: value}
				}
			}
			if right, err = p.assignExpr(right, t.val, value, t.line); err != nil {
				return nil, err
			}
		}
		left = p.newBinary(op, left, right)
	}
	return left, nil
}

// castTypes are the recognised `(type)` cast keywords.
var castTypes = map[string]bool{
	"bool": true, "boolean": true, "int": true, "integer": true,
	"float": true, "double": true, "real": true, "string": true,
	"array": true, "object": true,
}

func (p *parser) parseUnary() (model.Expr, error) {
	// Type cast: `(type) expr`.
	if p.isOp("(") && p.peek(1).kind == tIdent && castTypes[p.peek(1).val] &&
		p.peek(2).kind == tOp && p.peek(2).val == ")" {
		p.next() // (
		typ := p.next().val
		p.next() // )
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		// `(int) $ch = $h` casts the assignment, not the variable: symfony's
		// CurlResponse reads a handle that way.
		if x, err = p.phpxPrefixAssign(x); err != nil {
			return nil, err
		}
		return &model.Cast{Type: typ, X: x}, nil
	}
	if p.isOp("++") || p.isOp("--") {
		op := p.next().val
		x, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		if !isLValue(x) {
			return nil, fmt.Errorf("line %d: %s requires assignable target", p.cur().line, op)
		}
		return p.newUnary(op, x, false), nil
	}
	// The go runtime reads `*` in prefix position as the dereference operator.
	// php has no prefix `*`; a binary one reads past this level.
	if p.goRuntime && p.isOp("*") {
		p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &model.Deref{X: x}, nil
	}
	if p.isOp("!") || p.isOp("-") || p.isOp("+") || p.isOp("~") {
		op := p.next().val
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		// `!$a = f()` is `!($a = f())`, and `-$n = 3` is `-($n = 3)`: the
		// assignment binds to its variable.
		if x, err = p.phpxPrefixAssign(x); err != nil {
			return nil, err
		}
		return p.newUnary(op, x, false), nil
	}
	// `@expr` suppresses a diagnostic the expression raises as php 8 does:
	// it lowers error_reporting() to the fatal levels for the duration of the
	// expression and restores it after. `@$s = "b"` assigns and answers the
	// value, so the assignment folds onto the operand inside the marker.
	if p.isOp("@") {
		p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		if x, err = p.phpxPrefixAssign(x); err != nil {
			return nil, err
		}
		return &model.Unary{Op: "@", X: x}, nil
	}
	// `&$var` binds by value (the VM has no by-reference values), but the
	// parser keeps the marker as a Ref node so the formatter prints the source back
	// as written and the linter reports it.
	//
	// This reads the reference marker in front of a variable alone. Taken in
	// front of anything, it swallows the binary `&` of `echo 6 & 3`: the
	// operand parser reads `& 3` as a fresh reference expression and the
	// program prints 6.
	if p.isOp("&") && p.peek(1).kind == tVar {
		p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		if p.goRuntime {
			if !isLValue(x) {
				return nil, fmt.Errorf("line %d: & takes the address of a variable", p.cur().line)
			}
			return &model.AddrOf{X: x}, nil
		}
		return &model.Ref{X: x}, nil
	}
	return p.parseInstanceOf()
}

// parseInstanceOf qualifies a bare class name, leaving other operands to run time.
func (p *parser) parseInstanceOf() (model.Expr, error) {
	left, err := p.parsePow()
	if err != nil {
		return nil, err
	}
	for p.isKw("instanceof") {
		p.next()
		// parsePrimary strips a leading `\` before the name reaches the
		// constant-reference node and absoluteness is only visible here.
		absolute := p.isOp("\\")
		right, err := p.parsePow()
		if err != nil {
			return nil, err
		}
		if v, ok := right.(*model.Var); ok && v.Const {
			v.Name = p.qualify(v.Name, absolute)
		}
		left = p.newBinary("instanceof", left, right)
	}
	return left, nil
}

// parsePow parses a right-associative ** that binds tighter than unary minus.
func (p *parser) parsePow() (model.Expr, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}
	if p.isOp("**") {
		p.next()
		exp, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return p.newBinary("**", base, exp), nil
	}
	return base, nil
}

// parsePostfix parses a primary and the chain of member, index and call suffixes.
func (p *parser) parsePostfix() (model.Expr, error) {
	e, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	var guards []phpxGuard
	for {
		switch {
		case p.phpxClassOf():
			e = &model.Call{Name: "get_class", Args: []model.Expr{e}}
		case p.isOp("::"):
			next, err := p.phpxStaticOnValue(e)
			if err != nil {
				return nil, err
			}
			e = next
		case p.isOp("->") || p.isOp("?->"):
			if p.isOp("?->") {
				e = p.phpxNullsafe(&guards, e)
			}
			// Member/method access. The README floats `.` notation for fields,
			// but `.` is also PHP string concatenation (used throughout the
			// minitpl T1 target). Those are irreconcilable without type information and
			// v0 uses `->` for members and keeps `.` as concat.
			p.next()
			// `$obj->$m(...)` calls the method named by `$m`. Without the
			// parens it would be a dynamic property, which stays unsupported.
			//
			// This takes the bare variable alone. PHP 7's uniform variable syntax
			// made `$obj->$m["get"]()` mean `($obj->$m)["get"]()` and taking
			// the index here would call a different method than PHP does.
			if p.cur().kind == tVar && p.peek(1).kind == tOp && p.peek(1).val == "(" {
				varName := p.next().val
				args, firstClass, err := p.parseCallArgs()
				if err != nil {
					return nil, err
				}
				e = &model.MethodCall{Base: e, MethodExpr: &model.Var{Name: varName}, Args: args, FirstClass: firstClass}
				continue
			}
			// `$obj->$name` reads the property the variable names. An index
			// after it subscripts the property, which is PHP 7's uniform
			// variable syntax.
			if p.cur().kind == tVar {
				varName := p.next().val
				e = p.newPropExpr(e, p.newVar(varName))
				continue
			}
			// `$obj->{expr}(...)` calls the method the expression names and
			// `$obj->{expr}` reads the property it names. The braces hold a
			// name no plain variable can spell since PHP 7:
			// `$obj->{$calls["read"]}()` is the method `$calls` holds, where
			// the unbraced form would subscript a property.
			if p.isOp("{") {
				p.next()
				member, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				if err := p.eatOp("}"); err != nil {
					return nil, err
				}
				if !p.isOp("(") {
					e = p.newPropExpr(e, member)
					continue
				}
				args, firstClass, err := p.parseCallArgs()
				if err != nil {
					return nil, err
				}
				e = &model.MethodCall{Base: e, MethodExpr: member, Args: args, FirstClass: firstClass}
				continue
			}
			if p.cur().kind != tIdent {
				return nil, fmt.Errorf("line %d: expected member name", p.cur().line)
			}
			name := p.next().val
			if p.isOp("(") {
				args, firstClass, err := p.parseCallArgs()
				if err != nil {
					return nil, err
				}
				call := p.newMethodCall(e, name, args)
				call.FirstClass = firstClass
				e = call
			} else {
				e = p.newProp(e, name)
			}
		case p.isOp("["):
			p.next()
			if p.isOp("]") {
				// `$a[]` append target, represented as Index with nil index.
				p.next()
				e = p.newIndex(e, nil)
				continue
			}
			idx, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if err := p.eatOp("]"); err != nil {
				return nil, err
			}
			e = p.newIndex(e, idx)
		case p.isOp("("):
			// Calling a value as a function: `$fn($x)`, `$handlers[0]($x)`,
			// `(self::$includeFile)($file)`. Named calls never reach here;
			// parsePrimary consumes them.
			args, firstClass, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			e = &model.Invoke{Callee: e, Args: args, FirstClass: firstClass}
		case (p.isOp("++") || p.isOp("--")) && isLValue(e):
			e = p.newUnary(p.next().val, e, true)
		default:
			return phpxWrapGuards(guards, e), nil
		}
	}
}

func (p *parser) parsePrimary() (model.Expr, error) {
	t := p.cur()
	switch t.kind {
	case tVar:
		p.next()
		if t.val == "" {
			return p.phpxParseVarVar()
		}
		return p.newVar(t.val), nil

	case tInt, tFloat:
		p.next()
		v, err := numLit(t)
		if err != nil {
			return nil, err
		}
		return p.newLit(v), nil

	case tString:
		p.next()
		return p.newStringLit(t.val, t.raw), nil

	case tInterp:
		p.next()
		return p.parseInterp(t)

	case tInterpHeredoc:
		p.next()
		return p.parseInterpHeredoc(t)

	case tIdent:
		return p.parseIdentExpr()

	case tOp:
		switch t.val {
		case "\\":
			name, _, err := p.parseQualifiedName(true)
			if err != nil {
				return nil, err
			}
			if lit, ok := p.phpxQualifiedLit(name); ok {
				return lit, nil
			}
			return p.parseNamedExpr(name, true)
		case "(":
			p.next()
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if err := p.eatOp(")"); err != nil {
				return nil, err
			}
			return p.newParen(e), nil
		case "[":
			if p.goRuntime {
				return p.parseGoListLiteral()
			}
			if p.goSliceLitAhead() {
				return nil, fmt.Errorf("line %d: a go slice type needs an import statement", t.line)
			}
			return p.parseArrayLiteral("[", "]")
		case "{":
			if p.goRuntime {
				return p.parseGoMapLiteral()
			}
			return p.parseArrayLiteral("{", "}")
		}
	}
	return nil, fmt.Errorf("line %d: unexpected token %s", t.line, t)
}

// parseIdentExpr parses a keyword literal, new, array() or a bare call or constant.
func (p *parser) parseIdentExpr() (model.Expr, error) {
	// `static function () {}` is a closure declared to have no `$this`. Any
	// other `static` is the late-static-binding class name and falls through to
	// the qualified-name path below (`static::method()`).
	if p.isKw("static") && p.peek(1).kind == tIdent && isFuncKeyword(p.peek(1).val) {
		p.next() // static
		fnTok := p.next()
		cl, err := p.phpxClosureOf(fnTok.val)
		if err != nil {
			return nil, err
		}
		cl.Static = true
		return cl, nil
	}
	t := p.next()
	// `func` is phpscript's own keyword and not php's, so it stays exact; php
	// reads its own keywords without regard to case (`NEW`, `TRUE`, `ARRAY`).
	if t.val == "func" {
		cl, err := p.phpxClosureOf(t.val)
		if err != nil {
			return nil, err
		}
		return cl, nil
	}
	kw := strings.ToLower(t.val)
	switch kw {
	case "true":
		return p.newLit(true), nil
	case "false":
		return p.newLit(false), nil
	case "null":
		return p.newLit(nil), nil
	case "new":
		return p.parseNew()
	case "fn", "function":
		cl, err := p.phpxClosureOf(kw)
		if err != nil {
			return nil, err
		}
		return cl, nil
	case "list":
		return p.parseList()
	case "print":
		// In a go-runtime file `print` is go's builtin, which takes any
		// number of arguments; php's one-argument construct is the fallback.
		if p.goRuntime {
			break
		}
		return p.phpxPrint()
	case "yield":
		return p.phpxYield()
	case "throw":
		return p.phpxThrowExpr()
	case "clone":
		return p.phpxClone()
	case "match":
		if p.isOp("(") {
			return p.phpxMatch()
		}
	case "include", "include_once", "require", "require_once":
		return p.parseIncludeExpr(kw)
	case "array":
		if p.isOp("(") {
			if p.goRuntime {
				return nil, fmt.Errorf("line %d: the go runtime has no array(); write [] for a slice or {key: value} for a map", t.line)
			}
			return p.parseArrayLiteral("(", ")")
		}
		return p.newLit(nil), nil
	case "map":
		// The go runtime's map literal is go syntax and compares exactly.
		if t.val == "map" && p.goRuntime && p.isOp("[") {
			return p.parseGoMapTyped()
		}
		if p.goMapLitAhead() {
			return nil, fmt.Errorf("line %d: a go map type needs an import statement", t.line)
		}
	}
	name := t.val
	// `http.NewRequest(...)` and `http.StatusOK` name a member of a package
	// the file imported, the only place a dot is a name. See goimport.go.
	if full, _, ok := p.goMember(name); ok {
		return p.parseNamedExpr(full, true)
	}
	for p.isOp("\\") {
		p.next()
		if p.cur().kind != tIdent {
			return nil, fmt.Errorf("line %d: expected name segment", p.cur().line)
		}
		name += "\\" + p.next().val
	}
	if rest, ok := strings.CutPrefix(name, "namespace\\"); ok {
		if p.namespace != "" {
			rest = p.namespace + "\\" + rest
		}
		return p.parseNamedExpr(rest, true)
	}
	return p.parseNamedExpr(name, false)
}

func (p *parser) parseNamedExpr(name string, absolute bool) (model.Expr, error) {
	// `Class::` introduces a static member: a constant, a static property or a
	// static method call, told apart by the token that follows the operator.
	if p.isOp("::") {
		p.next()
		class := p.qualify(name, absolute)
		if p.cur().kind == tVar {
			if p.cur().val == "" {
				// `Class::${expr}` and `Class::$$name` name the property at
				// run time, where `Class::$name` names the literal `name`.
				name, err := p.phpxStaticPropName()
				if err != nil {
					return nil, err
				}
				if p.isOp("(") {
					args, firstClass, err := p.parseCallArgs()
					if err != nil {
						return nil, err
					}
					return &model.StaticCall{Class: class, MethodExpr: name, Args: args, FirstClass: firstClass}, nil
				}
				return &model.StaticProp{Class: class, NameExpr: name}, nil
			}
			varName := p.next().val
			// `Class::$m(...)` calls the static method named by `$m`;
			// without the parens it reads the static property `Class::$m`.
			if p.isOp("(") {
				args, firstClass, err := p.parseCallArgs()
				if err != nil {
					return nil, err
				}
				return &model.StaticCall{Class: class, MethodExpr: &model.Var{Name: varName}, Args: args, FirstClass: firstClass}, nil
			}
			return &model.StaticProp{Class: class, Name: varName}, nil
		}
		if method, ok, err := p.phpxStaticDynamicMember(class); ok || err != nil {
			return method, err
		}
		if p.cur().kind != tIdent {
			return nil, fmt.Errorf("line %d: expected member name after ::", p.cur().line)
		}
		member := p.next().val
		// php reads `Name::class` without regard to case (`Foo::CLASS`), and
		// the runtime compares the magic name lowercase.
		if strings.EqualFold(member, "class") && !p.isOp("(") {
			member = "class"
		}
		if p.isOp("(") {
			args, firstClass, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			return &model.StaticCall{Class: class, Method: member, Args: args, FirstClass: firstClass}, nil
		}
		return &model.ClassConst{Class: class, Name: member}, nil
	}

	// Function call vs. bare identifier (treated as constant lookup via a Call
	// without args is wrong; use a zero-arg function when parens are present).
	if p.isOp("(") {
		// `make([]T, 0, 10)` writes a type where php writes an expression;
		// no other call does. See goruntime.go.
		if !absolute && p.goBound(name) && p.atGoMake(name) {
			args, err := p.parseGoMakeArgs()
			if err != nil {
				return nil, err
			}
			return p.newCall(modelutil.GoNamespace+`\`+name, name, args), nil
		}
		args, firstClass, err := p.parseCallArgs()
		if err != nil {
			return nil, err
		}
		var call *model.Call
		switch {
		case !absolute && p.goBound(name):
			// A go builtin the file imported. A conversion of a literal is
			// the literal it converts to, folded here once and not on every
			// call; anything else resolves to the binding and keeps the
			// spelling the source used. See goruntime.go.
			if folded, ok := p.goFold(name, args); ok {
				return folded, nil
			}
			call = p.newCall(modelutil.GoNamespace+`\`+name, name, args)
		case !absolute && p.namespace != "" && !strings.ContainsRune(name, '\\'):
			call = p.newCall(p.qualifyCall(name), name, args)
		case !absolute && !strings.ContainsRune(name, '\\') && (len(p.imports) > 0 || len(p.funcImports) > 0):
			// phpx: a class alias of another case must not name the function;
			// a function import (`use function Ns\f;`) may.
			call = p.newCall(p.qualifyCall(name), "", args)
		default:
			call = p.newCall(p.qualify(name, absolute), "", args)
		}
		call.FirstClass = firstClass
		return call, nil
	}
	// Bare identifier: a constant. Model it as a Var so the env can resolve it,
	// or as a literal string fallback. A call-free Var lookup with no argument
	// marker is overkill; represent a Var reference.
	if name == "__NAMESPACE__" {
		return p.newLit(p.namespace), nil
	}
	// The parser compiles the magic constants and looks none up, the way php compiles
	// them. __LINE__ needs the token just consumed: the name itself.
	// The other two need a file, and stay names when the caller gave none.
	switch name {
	case "__LINE__":
		return p.newLit(p.toks[p.i-1].line), nil
	case "__FUNCTION__":
		return p.newLit(p.function), nil
	case "__CLASS__":
		return p.phpxMagicClass(), nil
	case "__TRAIT__":
		return p.newLit(p.trait), nil
	case "__METHOD__":
		// php spells a method Class::method, a free function by its name
		// alone, not ::name.
		if p.class != "" && p.function != "" {
			return p.newLit(p.class + "::" + p.function), nil
		}
		return p.newLit(p.function), nil
	case "__FILE__":
		if p.file != "" {
			return p.newLit(p.file), nil
		}
	case "__DIR__":
		if p.file != "" {
			return p.newLit(p.dir), nil
		}
	}
	if target, ok := p.constAlias[name]; ok && !absolute {
		name = target
	}
	return p.newConstRef(name), nil
}

// isFuncKeyword reports whether name introduces a function body.
func isFuncKeyword(name string) bool {
	return name == "func" || strings.EqualFold(name, "function") || strings.EqualFold(name, "fn")
}

// parseClosure parses a closure with its use list, whose captures bind by value.
func (p *parser) parseClosure() (*model.Closure, error) {
	// `function &() {}` declares a by-reference return; like the named form,
	// the parser records the marker and the closure returns by value.
	byRef := false
	if p.isOp("&") {
		p.next()
		byRef = true
	}
	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}
	var uses []model.ClosureUse
	if p.isKw("use") {
		p.next()
		uses, err = p.parseClosureUses()
		if err != nil {
			return nil, err
		}
	}
	returnType := p.parseReturnType()
	outerYield := p.sawYield
	p.sawYield = false
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	body = p.phpxGeneratorBody(params, uses, body, outerYield)
	return &model.Closure{Params: params, Uses: uses, Body: body, ReturnType: returnType, ByRef: byRef}, nil
}

// parseClosureUses parses a closure's `use ($a, &$b)` capture list.
func (p *parser) parseClosureUses() ([]model.ClosureUse, error) {
	if err := p.eatOp("("); err != nil {
		return nil, err
	}
	var uses []model.ClosureUse
	for !p.isOp(")") {
		byRef := false
		if p.isOp("&") {
			p.next()
			byRef = true
		}
		if p.cur().kind != tVar {
			return nil, fmt.Errorf("line %d: expected captured $var in use()", p.cur().line)
		}
		uses = append(uses, model.ClosureUse{Name: p.next().val, ByRef: byRef})
		if p.isOp(",") {
			p.next()
		}
	}
	return uses, p.eatOp(")")
}

// parseList parses a list() target, with an empty slot as a nil element.
func (p *parser) parseList() (model.Expr, error) {
	if err := p.eatOp("("); err != nil {
		return nil, err
	}
	mark := p.exprs.mark()
	for !p.isOp(")") {
		if p.isOp(",") {
			p.exprs.push(nil)
			p.next()
			continue
		}
		e, err := p.parseExpr()
		if err != nil {
			p.exprs.drop(mark)
			return nil, err
		}
		p.exprs.push(e)
		if p.isOp(",") {
			p.next()
		}
	}
	return &model.ListExpr{Elems: p.exprs.take(mark)}, p.eatOp(")")
}

// parseVarRef reads a variable and its accessors, stopping at "(".
func (p *parser) parseVarRef() (model.Expr, error) {
	if p.cur().kind != tVar {
		return nil, fmt.Errorf("line %d: expected a variable, got %s", p.cur().line, p.cur())
	}
	var e model.Expr = &model.Var{Name: p.next().val}
	for {
		switch {
		case p.isOp("["):
			p.next()
			if p.isOp("]") {
				return nil, fmt.Errorf("line %d: expected an index holding the name", p.cur().line)
			}
			idx, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if err := p.eatOp("]"); err != nil {
				return nil, err
			}
			e = p.newIndex(e, idx)
		case p.isOp("->") && p.peek(1).kind == tIdent:
			p.next()
			e = p.newProp(e, p.next().val)
		default:
			return e, nil
		}
	}
}

func (p *parser) parseNew() (model.Expr, error) {
	if p.isKw("class") {
		return p.parseAnonClass()
	}
	// phpx: `new readonly class(...) {}` marks every property of the anonymous class.
	if p.isKw("readonly") && p.peek(1).kind == tIdent && strings.EqualFold(p.peek(1).val, "class") {
		p.next()
		e, err := p.parseAnonClass()
		if err == nil {
			if n, ok := e.(*model.New); ok && n.Decl != nil {
				n.Decl.Readonly = true
			}
		}
		return e, err
	}
	// `new $className(...)`: a runtime value names the class. An index or a
	// property can hold that name as well as the variable. This takes the whole
	// reference including its accessors.
	// Leaving the accessors to parsePostfix would read
	// `new $renderers["json"]($data)` as `(new $renderers)["json"]($data)`,
	// which constructs the wrong value and then calls the result.
	// `new ($expr)(...)`: an expression in parentheses names the class.
	if p.isOp("(") {
		p.next()
		class, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if err := p.eatOp(")"); err != nil {
			return nil, err
		}
		n := &model.New{ClassExpr: class}
		if p.isOp("(") {
			args, err := p.parseArgs()
			if err != nil {
				return nil, err
			}
			n.Args = args
		}
		return n, nil
	}
	if p.cur().kind == tVar {
		class, err := p.parseVarRef()
		if err != nil {
			return nil, err
		}
		n := &model.New{ClassExpr: class}
		if p.isOp("(") {
			args, err := p.parseArgs()
			if err != nil {
				return nil, err
			}
			n.Args = args
		}
		return n, nil
	}
	class, absolute, err := p.parseQualifiedName(true)
	if err != nil {
		return nil, fmt.Errorf("line %d: expected class name after new: %w", p.cur().line, err)
	}
	// `new http.Request` names the type the import enumerated. See goimport.go.
	if full, _, ok := p.goMember(class); ok {
		class, absolute = full, true
	}
	n := &model.New{Class: p.qualify(class, absolute)}
	if strings.EqualFold(strings.TrimPrefix(n.Class, "\\"), "IntlDateFormatter") {
		// The constructor's parse() takes its offset by reference; a program
		// that builds one needs the runtime's reference arguments.
		model.PhpxAnyByRef.Store(true)
	}
	if prop, ok, perr := p.phpxNewStaticProp(n.Class); perr != nil {
		return nil, perr
	} else if ok {
		n = &model.New{ClassExpr: prop}
	}
	if p.isOp("(") {
		args, err := p.parseArgs()
		if err != nil {
			return nil, err
		}
		n.Args = args
	}
	return n, nil
}

// parseAnonClass parses new class, collecting its synthesized declaration on the program.
func (p *parser) parseAnonClass() (model.Expr, error) {
	line := p.cur().line
	p.next() // class
	n := &model.New{}
	if p.isOp("(") {
		args, err := p.parseArgs()
		if err != nil {
			return nil, err
		}
		n.Args = args
	}
	p.anonSeq++
	// php names an anonymous class with its file and line, and two files'
	// `class@anonymous$1` are different classes. The runtime hoists a
	// declaration under its name for the whole program, so a name shared
	// across files would resolve one file's class to another's.
	cd := &model.ClassDecl{Name: fmt.Sprintf("class@anonymous$%d@%s:%d", p.anonSeq, p.file, line), Filename: p.file}
	if err := p.parseClassHeritage(cd); err != nil {
		return nil, err
	}
	if !p.isOp("{") {
		return nil, fmt.Errorf("line %d: expected %q after new class, got %s", line, "{", p.cur())
	}
	if err := p.parseClassBody(cd); err != nil {
		return nil, err
	}
	n.Class, n.Decl = cd.Name, cd
	p.anonClasses = append(p.anonClasses, cd)
	return n, nil
}

// parseCallArgs parses an argument list and reports first-class callable syntax.
func (p *parser) parseCallArgs() ([]model.Expr, bool, error) {
	if p.atFirstClassMarker() {
		p.i += 5 // ( . . . )
		return nil, true, nil
	}
	args, err := p.parseArgs()
	return args, false, err
}

// atFirstClassMarker reports whether the next five tokens are the (...) marker.
func (p *parser) atFirstClassMarker() bool {
	return p.isOpAt(0, "(") && p.isOpAt(1, ".") && p.isOpAt(2, ".") && p.isOpAt(3, ".") && p.isOpAt(4, ")")
}

func (p *parser) isOpAt(n int, v string) bool {
	t := p.peek(n)
	return t.kind == tOp && t.val == v
}

func (p *parser) parseArgs() ([]model.Expr, error) {
	// `new` is the only form left reaching here, and php refuses the ellipsis
	// for it too: there is no callable to take, only a class to construct.
	if p.atFirstClassMarker() {
		return nil, fmt.Errorf("line %d: cannot create a Closure for a new expression", p.cur().line)
	}
	if err := p.eatOp("("); err != nil {
		return nil, err
	}
	mark := p.exprs.mark()
	for !p.isOp(")") {
		// `...$args` unpacks an array into the argument list; it reads as
		// three `.` operators, as a variadic parameter does.
		spread := p.isOp(".") && p.isOpAt(1, ".") && p.isOpAt(2, ".")
		if spread {
			p.i += 3
		}
		argName, named := p.phpxNamedArg()
		e, err := p.parseExpr()
		if err != nil {
			p.exprs.drop(mark)
			return nil, err
		}
		if spread {
			e = &model.Unary{Op: "...", X: e}
		}
		if named {
			e = phpxNamedValue(argName, e)
		}
		p.exprs.push(e)
		if p.isOp(",") {
			p.next()
			continue
		}
		break
	}
	return p.exprs.take(mark), p.eatOp(")")
}

func (p *parser) parseArrayLiteral(open, close string) (model.Expr, error) {
	if err := p.eatOp(open); err != nil {
		return nil, err
	}
	mark := p.items.mark()
	for !p.isOp(close) {
		if open == "[" && p.isOp(",") {
			p.items.push(model.ArrayItem{}) // a skipped slot of a destructuring pattern
			p.next()
			continue
		}
		// `&$x` takes its slot by reference: the literal holds the variable,
		// not the value, as array(1, &$x) in php does.
		ref := p.isOp("&")
		if ref {
			p.next()
		}
		spread := p.phpxSpreadItem()
		first, err := p.parseExpr()
		if err != nil {
			p.items.drop(mark)
			return nil, err
		}
		if spread {
			first = &model.Unary{Op: "...", X: first}
		}
		item := model.ArrayItem{Val: first, Ref: ref}
		if p.isOp("=>") {
			p.next()
			val, err := p.parseExpr()
			if err != nil {
				p.items.drop(mark)
				return nil, err
			}
			item = model.ArrayItem{Key: first, Val: val, Ref: ref}
		}
		p.items.push(item)
		if p.isOp(",") {
			p.next()
			continue
		}
		break
	}
	return p.newArrayLit(p.items.take(mark)), p.eatOp(close)
}
