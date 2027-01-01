package engine

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
)

type loopContext struct {
	breaks         []int
	continues      []int
	continueTarget int
	// writeBack emits the instructions a by-reference foreach needs before
	// control leaves its body: they copy the loop variable back into the
	// element it came from. Every other loop leaves it nil. `break` and
	// `return` leave without reaching the end of the body and they emit it
	// as well: a reference makes the element live, and PHP keeps a write made
	// before the jump.
	writeBack func() error
}

type compiler struct {
	program Program
	locals  map[string]int
	loops   []loopContext
	// class is the name of the class whose method body the compiler walks,
	// or "" at top level. `self`, `static` and `parent` resolve to it, the
	// same collapse the interpreter's resolveClassName makes at run time.
	class    string
	nextIter int
	// statics maps a `static $x` name of the function under compilation to
	// the constant-pool index of its declaring *model.StaticVar node.
	// References after the declaration compile against the live bag and no
	// frame slot and a recursive call observes the caller's writes. It stays
	// nil at top level and inside closures, where the compiler rejects the
	// statement.
	statics map[string]int
	// closure reports that the compiler walks a closure body, where `static
	// $x` counts per closure value and stays with the interpreter.
	inClosure bool
	// netHTTP reports that the program imports net/http, where a handler
	// registration takes a PHP callable the bytecode engine cannot fill.
	netHTTP bool
	// cover emits a counter hook before every counted statement; coverAtomic
	// makes each hook a one-time mark.
	cover       bool
	coverAtomic bool
	// quiet marks an isset()/empty() argument's property reads, quietFinal the one the call answers.
	quiet      bool
	quietFinal bool
	// spans maps every statement to its source lines, and line is the line the
	// statement being compiled starts on.
	spans map[model.Stmt]model.SourceSpan
	line  int
}

// Compile validates and lowers the entire AST, refusing any node it cannot execute.
func Compile(ast *model.Program) (*Program, error) {
	return compile(ast, false, false)
}

// CompileCovered lowers the program with a counter hook on every statement; atomic makes each hook a one-time mark.
func CompileCovered(ast *model.Program, atomic bool) (*Program, error) {
	return compile(ast, true, atomic)
}

func compile(ast *model.Program, cover, coverAtomic bool) (program *Program, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			program = nil
			err = fmt.Errorf("flatstack: compiler panic: %v", recovered)
		}
	}()
	c := &compiler{locals: make(map[string]int), netHTTP: importsNetHTTP(ast), cover: cover, coverAtomic: coverAtomic}
	c.program.coverAtomic = coverAtomic
	if ast != nil {
		c.spans = ast.SourceSpans
		if err := c.collectClasses(ast); err != nil {
			return nil, err
		}
		for _, class := range c.program.classes {
			for _, method := range class.Methods {
				if method == nil {
					continue
				}
				if err := c.classMethod(class.Name, method, "class."+class.Name+"."+method.Name); err != nil {
					return nil, err
				}
			}
		}
		for i, stmt := range ast.Stmts {
			if err := c.stmtCounted(stmt, fmt.Sprintf("stmt[%d]", i)); err != nil {
				return nil, err
			}
		}
	}
	fuseProgram(&c.program)
	c.program.nameSlots = c.locals
	if len(c.program.userFuncs) > 0 {
		c.program.userFuncsFold = make(map[string]userFuncDef, len(c.program.userFuncs))
		for name, def := range c.program.userFuncs {
			c.program.userFuncsFold[strings.ToLower(name)] = def
		}
	}
	return &c.program, nil
}

func (c *compiler) emit(inst instruction) int {
	index := len(c.program.code)
	c.program.code = append(c.program.code, inst)
	c.program.lines = append(c.program.lines, c.line)
	return index
}

// index emits a read of node[idx]; flag 1 is an isset()/empty() argument and 2 a ?? operand.
func (c *compiler) index(node *model.Index, flag int, path string) error {
	if err := c.expr(node.Base, path+".base"); err != nil {
		return err
	}
	// An index key is an expression php reads the ordinary way, with no
	// __isset before a __get, even inside an isset() or ?? argument.
	enclosingQuiet, enclosingFinal := c.quiet, c.quietFinal
	c.quiet, c.quietFinal = false, false
	err := c.expr(node.Index, path+".index")
	c.quiet, c.quietFinal = enclosingQuiet, enclosingFinal
	if err != nil {
		return err
	}
	c.emit(instruction{op: opIndex, a: flag})
	return nil
}

func (c *compiler) constant(value any) int {
	index := len(c.program.constants)
	c.program.constants = append(c.program.constants, value)
	return index
}

// methodName pushes the method a first-class callable names: the literal when the
// syntax spells it, the expression when the `$obj->$m(...)` spelling holds it in
// a value. The two call opcodes carry it in their own fields instead, which is
// why this is only the callable form's.
func (c *compiler) methodName(name string, expr model.Expr, path string) error {
	if expr == nil {
		c.emit(instruction{op: opPushConst, a: c.constant(name)})
		return nil
	}
	return c.expr(expr, path+".method")
}

func (c *compiler) slot(name string) int {
	if slot, ok := c.locals[name]; ok {
		return slot
	}
	slot := len(c.program.localNames)
	c.locals[name] = slot
	c.program.localNames = append(c.program.localNames, name)
	return slot
}

func (c *compiler) block(statements []model.Stmt, path string) error {
	for i, stmt := range statements {
		if err := c.stmtCounted(stmt, fmt.Sprintf("%s[%d]", path, i)); err != nil {
			return err
		}
	}
	return nil
}

// stmtCounted compiles one statement behind a coverage hook.
func (c *compiler) stmtCounted(stmt model.Stmt, path string) error {
	previous := c.line
	if span, ok := c.spans[stmt]; ok {
		c.line = span.Start
	}
	defer func() { c.line = previous }()
	if c.cover && coverableStmt(stmt) {
		slot := len(c.program.coverSites)
		c.program.coverSites = append(c.program.coverSites, stmt)
		c.program.coverCounts = append(c.program.coverCounts, atomic.Int64{})
		c.emit(instruction{op: opCover, a: slot})
	}
	return c.stmt(stmt, path)
}

// coverableStmt reports whether a statement executes; a declaration does not.
func coverableStmt(s model.Stmt) bool {
	switch s.(type) {
	case *model.FuncDecl, *model.ClassDecl, *model.InterfaceDecl, *model.Use:
		return false
	}
	return true
}

func (c *compiler) stmt(stmt model.Stmt, path string) error {
	switch node := stmt.(type) {
	case *model.InlineHTML:
		c.emit(instruction{op: opPushConst, a: c.constant(node.Text)})
		c.emit(instruction{op: opEcho})
	case *model.Echo:
		for i, argument := range node.Args {
			if err := c.expr(argument, fmt.Sprintf("%s.echo[%d]", path, i)); err != nil {
				return err
			}
			c.emit(instruction{op: opEcho})
		}
	case *model.ExprStmt:
		if err := c.expr(node.X, path+".expr"); err != nil {
			return err
		}
		c.emit(instruction{op: opPop})
	case *model.Assign:
		return c.assignment(node.Target, node.Op, node.Value, false, path)
	case *model.If:
		if err := c.expr(node.Cond, path+".cond"); err != nil {
			return err
		}
		falseJump := c.emit(instruction{op: opJumpFalse, target: -1})
		if err := c.block(node.Then, path+".then"); err != nil {
			return err
		}
		endJump := c.emit(instruction{op: opJump, target: -1})
		c.program.code[falseJump].target = len(c.program.code)
		if err := c.block(node.Else, path+".else"); err != nil {
			return err
		}
		c.program.code[endJump].target = len(c.program.code)
	case *model.For:
		return c.forStmt(node, path)
	case *model.DoWhile:
		return c.doWhileStmt(node, path)
	case *model.Foreach:
		return c.foreachStmt(node, path)
	case *model.Use:
		// The parser resolves imports; they emit no code.
	case *model.ConstDecl:
		for i, entry := range node.Consts {
			if err := c.expr(entry.Default, fmt.Sprintf("%s.const[%d]", path, i)); err != nil {
				return err
			}
			c.emit(instruction{op: opDefineConst, name: entry.Name})
		}
	case *model.Global:
		// phpx binds the name to the global frame, and the binding lives in
		// the interpreter's frame stack (runner/phpx.go). The engine has no
		// frame to aim at and declines the program, and the whole of it
		// delegates to the runner, which is the atomic fallback
		// docs/flatstack.md requires.
		return unsupported(path, "statement *model.Global")
	case *model.StaticVar:
		return c.staticVar(node, path)
	case *model.Declare:
		// No directive changes how the engine behaves; the block form still
		// wraps ordinary code.
		return c.block(node.Body, path+".body")
	case *model.Unset:
		return c.unsetStmt(node, path)
	case *model.Switch:
		return c.switchStmt(node, path)
	case *model.Try:
		return c.tryStmt(node, path)
	case *model.Throw:
		if err := c.expr(node.X, path+".value"); err != nil {
			return err
		}
		c.emit(instruction{op: opThrow})
	case *model.ClassDecl:
		// collectClasses hoists top-level classes before execution. Nested
		// declarations do nothing here, matching the interpreter.
	case *model.InterfaceDecl:
		// An interface is a contract checked by collectClasses. It declares no
		// storage and no body and it emits no code.
	case *model.Include:
		if err := c.include(node, path); err != nil {
			return err
		}
		c.emit(instruction{op: opPop})
	case *model.FuncDecl:
		if node.Class != "" {
			for _, class := range c.program.classes {
				if class.Name == node.Class {
					class.Methods[node.Name] = node
					break
				}
			}
			return c.classMethod(node.Class, node, path)
		}
		// phpx declares a function below the top level when control reaches
		// it (runner/phpx_funcdecl.go); the engine compiles every function
		// up front, so the whole program delegates to the runner.
		if !strings.HasPrefix(path, "stmt[") || strings.Contains(path, ".") {
			return unsupported(path, "function declared below the top level")
		}
		return c.funcDecl(node, path)
	case *model.Return:
		if node.Value != nil {
			if err := c.expr(node.Value, path+".value"); err != nil {
				return err
			}
		} else {
			c.emit(instruction{op: opPushConst, a: c.constant(nil)})
		}
		// Returning leaves every enclosing loop at once and each by-reference
		// foreach on the way out writes its loop variable back first. The
		// return value is already on the stack and each write-back is stack
		// balanced and it stays on top.
		for i := len(c.loops) - 1; i >= 0; i-- {
			if c.loops[i].writeBack == nil {
				continue
			}
			if err := c.loops[i].writeBack(); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opReturn})
	case *model.Label, *model.Goto:
		return unsupported(path, "goto")
	case *model.Break:
		if node.Levels > 1 {
			return unsupported(path, "break with a level")
		}
		if len(c.loops) == 0 {
			return unsupported(path, "break outside loop")
		}
		jump := c.emit(instruction{op: opJump, target: -1})
		index := len(c.loops) - 1
		c.loops[index].breaks = append(c.loops[index].breaks, jump)
	case *model.Continue:
		if node.Levels > 1 {
			return unsupported(path, "continue with a level")
		}
		loopIndex := -1
		for i := len(c.loops) - 1; i >= 0; i-- {
			if c.loops[i].continueTarget != -1 {
				loopIndex = i
				break
			}
		}
		if loopIndex < 0 {
			return unsupported(path, "continue outside loop")
		}
		jump := c.emit(instruction{op: opJump, target: -1})
		c.loops[loopIndex].continues = append(c.loops[loopIndex].continues, jump)
	default:
		return unsupported(path, "statement %T", stmt)
	}
	return nil
}

// collectClasses registers the classes a program declares, after holding every
// one of them that declares `implements` to its contract. The check is the same
// AST name comparison the interpreter runs in hoist and a violated contract
// fails on both backends and not on one of them; the caller turns the error
// into the RuntimeException a script catches.
//
// The contract is checked after the decline loop and only for a program this
// engine will compile. A class that declares `extends` or a trait is declined
// below, and the fork's interpreter answers its contract from the finished
// class, where a parent's method counts; checking first refused a program the
// fork then never got to run.
func (c *compiler) collectClasses(prog *model.Program) error {
	stmts := prog.Stmts
	for _, stmt := range stmts {
		if trait, ok := stmt.(*model.TraitDecl); ok {
			// The overlay flattens a trait's members into each class that
			// says `use`, and the engine builds its class table from the
			// declarations alone. Declining the program keeps the whole of it
			// on the interpreter, the atomic fallback docs/flatstack.md
			// requires.
			return unsupported("trait."+trait.Name, "trait")
		}
		decl, ok := stmt.(*model.ClassDecl)
		if !ok {
			continue
		}
		if len(decl.Traits) > 0 {
			return unsupported("class."+decl.Name, "trait")
		}
		// The fork refuses `new` on an abstract class and a call to a method
		// without a body, and the engine builds a class table with neither
		// check. Declining the program keeps the whole of it on the
		// interpreter, the atomic fallback docs/flatstack.md requires.
		if decl.Abstract {
			return unsupported("class."+decl.Name, "abstract")
		}
		// A protected or private property is refused outside its class, and
		// the engine reads and writes a property with no caller class to
		// check against.
		for _, field := range decl.Fields {
			if field.Visibility == "private" || field.Visibility == "protected" || field.Readonly {
				return unsupported("class."+decl.Name, "property visibility")
			}
		}
		if decl.Readonly {
			return unsupported("class."+decl.Name, "readonly class")
		}
		for _, method := range decl.Methods {
			if method.Abstract {
				return unsupported("class."+decl.Name, "abstract")
			}
			// A destructor runs when the instance's last reference goes, and
			// the engine tracks no reference. Declining the program keeps the
			// whole of it on the interpreter, the atomic fallback
			// docs/flatstack.md requires; see runner/phpx_destruct.go.
			if method.Name == "__destruct" {
				return unsupported("class."+decl.Name, "destructor")
			}
			// The engine reads a missing property as null; it runs no magic
			// accessor. Declining the program keeps the whole of it on the
			// interpreter, the atomic fallback docs/flatstack.md requires.
			switch method.Name {
			case "__get", "__set", "__isset", "__unset", "__call", "__callStatic":
				return unsupported("class."+decl.Name, "magic method %s", method.Name)
			}
			// A promoted constructor parameter declares a property the
			// interpreter's hoist adds; the engine's class table does not.
			for _, param := range method.Params {
				if param.Modifiers != "" {
					return unsupported("class."+decl.Name, "promotion")
				}
			}
		}
		// phpx inherits the parent's members when it hoists a class, and the
		// engine builds its own class table from the declarations without that
		// flattening. Declining the program runs all of it on the interpreter,
		// the atomic fallback docs/flatstack.md requires.
		if decl.Parent != "" {
			return unsupported("class."+decl.Name, "extends")
		}
		class := &model.Class{
			Name:       decl.Name,
			Implements: modelutil.InterfaceNames(decl, stmts),
			Fields:     decl.Fields,
			Statics:    decl.Statics,
			Consts:     decl.Consts,
			Methods:    make(map[string]*model.FuncDecl, len(decl.Methods)),
		}
		for _, method := range decl.Methods {
			class.Methods[method.Name] = method
		}
		c.program.classes = append(c.program.classes, class)
	}
	if err := modelutil.CheckInterfaceContracts(prog); err != nil {
		return err
	}
	return nil
}

func (c *compiler) classMethod(className string, node *model.FuncDecl, path string) error {
	jumpAround := c.emit(instruction{op: opJump, target: -1})
	funcPC := len(c.program.code)
	enclosing := c.loops
	c.loops = nil
	enclosingClass := c.class
	c.class = className
	enclosingStatics, enclosingClosure := c.statics, c.inClosure
	c.statics, c.inClosure = map[string]int{}, false
	enclosingQuiet, enclosingFinal := c.quiet, c.quietFinal
	c.quiet, c.quietFinal = false, false
	defer func() {
		c.loops = enclosing
		c.class = enclosingClass
		c.statics, c.inClosure = enclosingStatics, enclosingClosure
		c.quiet, c.quietFinal = enclosingQuiet, enclosingFinal
	}()
	paramSlots := make([]int, 0, 1+len(node.Params))
	paramSlots = append(paramSlots, c.slot("this"))
	variadicSlot, err := c.paramSlots(node, &paramSlots, path)
	if err != nil {
		return err
	}
	if err := c.paramDefaults(node, path); err != nil {
		return err
	}
	if err := c.block(node.Body, path+".body"); err != nil {
		return err
	}
	c.emit(instruction{op: opPushConst, a: c.constant(nil)})
	c.emit(instruction{op: opReturn})
	c.program.code[jumpAround].target = len(c.program.code)
	if c.program.userFuncs == nil {
		c.program.userFuncs = make(map[string]userFuncDef)
	}
	c.program.userFuncs[className+"::"+node.Name] = userFuncDef{entryPC: funcPC, paramSlots: paramSlots, variadicSlot: variadicSlot, decl: node}
	return nil
}

// paramSlots appends the positional slots and returns the variadic collector's slot, or -1 if the signature takes none.
func (c *compiler) paramSlots(node *model.FuncDecl, slots *[]int, path string) (int, error) {
	variadicSlot := -1
	for i, param := range node.Params {
		if param.Variadic {
			if i != len(node.Params)-1 {
				return -1, unsupported(fmt.Sprintf("%s.param[%d]", path, i), "variadic parameter before the last")
			}
			variadicSlot = c.slot(param.Name)
			continue
		}
		*slots = append(*slots, c.slot(param.Name))
	}
	return variadicSlot, nil
}

// paramDefaults emits the prologue binding each unset parameter to its default expression.
func (c *compiler) paramDefaults(node *model.FuncDecl, path string) error {
	for i, param := range node.Params {
		if param.Default == nil || param.Variadic {
			continue
		}
		slot := c.slot(param.Name)
		c.emit(instruction{op: opInitialized, a: slot})
		bound := c.emit(instruction{op: opJumpTrue, target: -1})
		if err := c.expr(param.Default, fmt.Sprintf("%s.param[%d].default", path, i)); err != nil {
			return err
		}
		c.emit(instruction{op: opStore, a: slot})
		c.program.code[bound].target = len(c.program.code)
	}
	return nil
}

func (c *compiler) include(node *model.Include, path string) error {
	if err := c.expr(node.Path, path+".path"); err != nil {
		return err
	}
	once := 0
	if node.Once {
		once = 1
	}
	c.emit(instruction{op: opInclude, a: once, name: node.Keyword})
	return nil
}

// tryStmt lays out body, catches and finally, running finally for an unmatched error.
func (c *compiler) tryStmt(node *model.Try, path string) error {
	group := len(c.program.catchGroups)
	pendingSlot := c.slot(fmt.Sprintf("\x00try-pending-%d", group))
	clauses := make([]catchClause, len(node.Catches))
	for i, catch := range node.Catches {
		clauses[i] = catchClause{declaredType: catch.Type, local: -1, target: -1}
		if catch.Var != "" {
			clauses[i].local = c.slot(catch.Var)
		}
	}
	c.program.catchGroups = append(c.program.catchGroups, clauses)

	push := c.emit(instruction{op: opTryPush, a: group, c: pendingSlot, target: -1})
	if err := c.block(node.Body, path+".body"); err != nil {
		return err
	}
	pop := c.emit(instruction{op: opTryPop})
	c.program.code[push].b = pop
	// Every completed path leaves through one of these jumps, patched to the
	// finally block once finallyTarget names its address.
	exits := []int{c.emit(instruction{op: opJump, target: -1})}

	for i := range node.Catches {
		clauses[i].target = len(c.program.code)
		if err := c.block(node.Catches[i].Body, fmt.Sprintf("%s.catch[%d]", path, i)); err != nil {
			return err
		}
		exits = append(exits, c.emit(instruction{op: opJump, target: -1}))
	}

	finallyTarget := len(c.program.code)
	for _, jump := range exits {
		c.program.code[jump].target = finallyTarget
	}
	c.program.code[push].target = finallyTarget
	if len(node.Finally) > 0 {
		if err := c.block(node.Finally, path+".finally"); err != nil {
			return err
		}
	}
	// Reached on every path out of the try, and does nothing unless the VM
	// parked an unmatched error in pendingSlot.
	c.emit(instruction{op: opRethrow, a: pendingSlot})
	return nil
}

func (c *compiler) funcDecl(node *model.FuncDecl, path string) error {
	jumpAround := c.emit(instruction{op: opJump, target: -1})
	funcPC := len(c.program.code)

	// A function body is its own control-flow scope: a loop around the
	// declaration is not a loop this body can break out of or write back to.
	// The body also sits outside any class and `self::` resolves to nothing.
	enclosing := c.loops
	c.loops = nil
	enclosingClass := c.class
	c.class = ""
	enclosingStatics, enclosingClosure := c.statics, c.inClosure
	c.statics, c.inClosure = map[string]int{}, false
	enclosingQuiet, enclosingFinal := c.quiet, c.quietFinal
	c.quiet, c.quietFinal = false, false
	defer func() {
		c.loops = enclosing
		c.class = enclosingClass
		c.statics, c.inClosure = enclosingStatics, enclosingClosure
		c.quiet, c.quietFinal = enclosingQuiet, enclosingFinal
	}()

	paramSlots := make([]int, 0, len(node.Params))
	variadicSlot, err := c.paramSlots(node, &paramSlots, path)
	if err != nil {
		return err
	}
	if err := c.paramDefaults(node, path); err != nil {
		return err
	}

	if err := c.block(node.Body, path+".body"); err != nil {
		return err
	}
	c.emit(instruction{op: opPushConst, a: c.constant(nil)})
	c.emit(instruction{op: opReturn})

	endPC := len(c.program.code)
	c.program.code[jumpAround].target = endPC

	if c.program.userFuncs == nil {
		c.program.userFuncs = make(map[string]userFuncDef)
	}
	c.program.userFuncs[node.Name] = userFuncDef{
		entryPC:      funcPC,
		paramSlots:   paramSlots,
		variadicSlot: variadicSlot,
		decl:         node,
	}
	return nil
}

func (c *compiler) switchStmt(node *model.Switch, path string) error {
	if err := c.expr(node.Cond, path+".cond"); err != nil {
		return err
	}
	conditionSlot := c.slot(fmt.Sprintf("\x00switch-%d", len(c.program.code)))
	c.emit(instruction{op: opStore, a: conditionSlot})
	caseJumps := make([]int, len(node.Cases))
	for i, switchCase := range node.Cases {
		c.emit(instruction{op: opLoad, a: conditionSlot})
		if err := c.expr(switchCase.Value, fmt.Sprintf("%s.case[%d].value", path, i)); err != nil {
			return err
		}
		c.emit(instruction{op: opBinary, b: binEq, name: "=="})
		caseJumps[i] = c.emit(instruction{op: opJumpTrue, target: -1})
	}
	defaultJump := c.emit(instruction{op: opJump, target: -1})
	c.loops = append(c.loops, loopContext{continueTarget: -1})
	// Emit the arms in source order so an empty case falls through to the
	// label the source put next, which is `default` when it is written there.
	// DefaultAt is the number of case arms before `default`; a switch without
	// one jumps past every arm.
	for i := 0; i <= len(node.Cases); i++ {
		if node.HasDefault && i == node.DefaultAt {
			c.program.code[defaultJump].target = len(c.program.code)
			if err := c.block(node.Default, path+".default"); err != nil {
				return err
			}
		}
		if i == len(node.Cases) {
			break
		}
		c.program.code[caseJumps[i]].target = len(c.program.code)
		if err := c.block(node.Cases[i].Body, fmt.Sprintf("%s.case[%d].body", path, i)); err != nil {
			return err
		}
	}
	if !node.HasDefault {
		c.program.code[defaultJump].target = len(c.program.code)
	}
	endPC := len(c.program.code)
	control := &c.loops[len(c.loops)-1]
	for _, patch := range control.breaks {
		c.program.code[patch].target = endPC
	}
	c.loops = c.loops[:len(c.loops)-1]
	return nil
}

func (c *compiler) forStmt(node *model.For, path string) error {
	if node.Init != nil {
		if err := c.stmt(node.Init, path+".init"); err != nil {
			return err
		}
	}
	conditionPC := len(c.program.code)
	var endCondition int = -1
	if node.Cond != nil {
		if err := c.expr(node.Cond, path+".cond"); err != nil {
			return err
		}
		endCondition = c.emit(instruction{op: opJumpFalse, target: -1})
	}
	c.loops = append(c.loops, loopContext{continueTarget: -2})
	if err := c.block(node.Body, path+".body"); err != nil {
		return err
	}
	postPC := len(c.program.code)
	loop := &c.loops[len(c.loops)-1]
	loop.continueTarget = postPC
	for _, patch := range loop.continues {
		c.program.code[patch].target = postPC
	}
	if node.Post != nil {
		if err := c.stmt(node.Post, path+".post"); err != nil {
			return err
		}
	}
	c.emit(instruction{op: opJump, target: conditionPC})
	endPC := len(c.program.code)
	if endCondition >= 0 {
		c.program.code[endCondition].target = endPC
	}
	for _, patch := range loop.breaks {
		c.program.code[patch].target = endPC
	}
	c.loops = c.loops[:len(c.loops)-1]
	return nil
}

// doWhileStmt lowers `do { ... } while (cond);` so the body runs once.
func (c *compiler) doWhileStmt(node *model.DoWhile, path string) error {
	startPC := len(c.program.code)
	c.loops = append(c.loops, loopContext{continueTarget: -2})
	if err := c.block(node.Body, path+".body"); err != nil {
		return err
	}
	condPC := len(c.program.code)
	loop := &c.loops[len(c.loops)-1]
	loop.continueTarget = condPC
	for _, patch := range loop.continues {
		c.program.code[patch].target = condPC
	}
	if err := c.expr(node.Cond, path+".cond"); err != nil {
		return err
	}
	c.emit(instruction{op: opJumpTrue, target: startPC})
	endPC := len(c.program.code)
	for _, patch := range loop.breaks {
		c.program.code[patch].target = endPC
	}
	c.loops = c.loops[:len(c.loops)-1]
	return nil
}

// compactCall translates compact() into the named array, leaving an unset name out.
func (c *compiler) compactCall(node *model.Call, path string) error {
	if len(node.Args) == 0 {
		return unsupported(path, "compact() with no names")
	}

	// A function static lives in a bag and no slot and a name that
	// resolves to one has nothing for either form to read.
	for _, argument := range node.Args {
		if literal, ok := modelutil.UnwrapParenthesized(argument).(*model.Lit); ok {
			if name, isString := literal.Value.(string); isString {
				if _, isStatic := c.staticSlot(name); isStatic {
					return unsupported(path, "compact() of a function static")
				}
			}
		}
	}

	c.emit(instruction{op: opCompactInit, a: len(node.Args)})
	for i, argument := range node.Args {
		if literal, ok := modelutil.UnwrapParenthesized(argument).(*model.Lit); ok {
			if name, isString := literal.Value.(string); isString && name != "" {
				c.emit(instruction{op: opCompactEntry, a: c.slot(name), name: name})
				continue
			}
		}
		// The name is whatever the expression answers. A cast writes the
		// lookup a string to work with, the way the binding's variadic
		// string parameter coerces one.
		if err := c.expr(argument, fmt.Sprintf("%s.name[%d]", path, i)); err != nil {
			return err
		}
		c.emit(instruction{op: opCast, name: "string"})
		c.emit(instruction{op: opCompactDynamic})
	}
	return nil
}

// unsetStmt lowers `unset(...)`, delegating a target that holds no instruction to the interpreter.
func (c *compiler) unsetStmt(node *model.Unset, path string) error {
	for i, target := range node.Targets {
		targetPath := fmt.Sprintf("%s.target[%d]", path, i)
		switch t := modelutil.UnwrapParenthesized(target).(type) {
		case *model.Var:
			if nodeConst, ok := c.staticSlot(t.Name); ok {
				// `unset(static $x's name)` clears the binding for this call
				// but leaves the bag entry, an interpreter subtlety no fixture
				// exercises; keep the program with the interpreter.
				_ = nodeConst
				return unsupported(targetPath, "unset of a function static")
			}
			c.emit(instruction{op: opUnsetLocal, a: c.slot(t.Name)})
		case *model.PropAccess:
			if t.NameExpr != nil {
				return unsupported(targetPath, "dynamic property name")
			}
			if err := c.expr(t.Base, targetPath+".base"); err != nil {
				return err
			}
			c.emit(instruction{op: opUnsetProp, name: t.Name})
		case *model.Index:
			if t.Index == nil {
				return unsupported(targetPath, "unset of an append target")
			}
			// Removing from a native slice answers a shorter one, which has
			// to go back where the base came from. A local is the only lvalue
			// the stack still knows at that point and any other base keeps
			// the program with the interpreter and drops no
			// replacement on the floor.
			slot := -1
			if base, ok := modelutil.UnwrapParenthesized(t.Base).(*model.Var); ok {
				if _, isStatic := c.staticSlot(base.Name); isStatic {
					return unsupported(targetPath, "unset of an index of a function static")
				}
				slot = c.slot(base.Name)
			} else {
				return unsupported(targetPath, "unset of an index of %T", t.Base)
			}
			if err := c.expr(t.Base, targetPath+".base"); err != nil {
				return err
			}
			if err := c.expr(t.Index, targetPath+".index"); err != nil {
				return err
			}
			c.emit(instruction{op: opUnsetIndex, a: slot})
		default:
			return unsupported(targetPath, "unset target %T", target)
		}
	}
	return nil
}

func (c *compiler) foreachStmt(node *model.Foreach, path string) error {
	keyTarget, valueTarget := node.KeyTarget, node.ValTarget
	if keyTarget == nil && node.KeyVar != "" {
		keyTarget = &model.Var{Name: node.KeyVar}
	}
	if valueTarget == nil && node.ValVar != "" {
		valueTarget = &model.Var{Name: node.ValVar}
	}
	if valueTarget == nil {
		return unsupported(path+".value", "missing foreach target")
	}
	if err := c.expr(node.Source, path+".source"); err != nil {
		return err
	}
	iterator := c.nextIter
	c.nextIter++
	keySlot := -1
	if keyTarget != nil {
		keySlot = c.slot(fmt.Sprintf("\x00foreach-key-%d", iterator))
	}
	valueSlot := c.slot(fmt.Sprintf("\x00foreach-value-%d", iterator))
	c.emit(instruction{op: opIterInit, a: iterator})
	nextPC := len(c.program.code)
	next := c.emit(instruction{op: opIterNext, a: iterator, b: keySlot, c: valueSlot, target: -1})
	if keyTarget != nil {
		c.emit(instruction{op: opLoad, a: keySlot})
		if err := c.storeTop(keyTarget, "foreach", path+".key"); err != nil {
			return err
		}
	}
	c.emit(instruction{op: opLoad, a: valueSlot})
	// `foreach ($a as $v)` binds a copy of the element and `foreach ($a as &$v)`
	// binds the element itself. The copy is only made when the body assigns
	// through the target, since that is the only way to observe the difference,
	// and copying every element of every loop would charge the common
	// read-only loop for a semantic it does not use.
	if !node.ByRef && modelutil.AssignsTo(valueTarget, node.Body) {
		c.emit(instruction{op: opCopyValue})
	}
	if err := c.storeTop(valueTarget, "foreach", path+".value"); err != nil {
		return err
	}

	// writeBack pushes the loop variable and stores it into the element it came
	// from. The compiler emits it at each point control leaves the body of a
	// by-reference loop, and never for a by-value one.
	var writeBack func() error
	if node.ByRef {
		writeBack = func() error {
			if err := c.expr(valueTarget, path+".writeback"); err != nil {
				return err
			}
			c.emit(instruction{op: opIterSet, a: iterator})
			return nil
		}
	}

	c.loops = append(c.loops, loopContext{continueTarget: -2, writeBack: writeBack})
	if err := c.block(node.Body, path+".body"); err != nil {
		return err
	}

	// Falling off the end of the body and `continue` both resume the loop and
	// they share one write-back.
	continuePC := len(c.program.code)
	if writeBack != nil {
		if err := writeBack(); err != nil {
			return err
		}
	}
	c.emit(instruction{op: opJump, target: nextPC})

	// `break` leaves the loop, and needs its own write-back because it skips
	// the one above. A by-value loop has none and its breaks jump straight to
	// the close and this block emits nothing.
	breakPC := len(c.program.code)
	if writeBack != nil {
		if err := writeBack(); err != nil {
			return err
		}
		c.emit(instruction{op: opJump, target: -1})
	}

	closePC := len(c.program.code)
	c.emit(instruction{op: opIterClose, a: iterator})
	c.program.code[next].target = closePC
	if writeBack != nil {
		// Patch the jump the break write-back ends with. Without one, breakPC
		// already is closePC and the compiler emits nothing.
		c.program.code[closePC-1].target = closePC
	}
	loop := &c.loops[len(c.loops)-1]
	loop.continueTarget = continuePC
	for _, patch := range loop.breaks {
		c.program.code[patch].target = breakPC
	}
	for _, patch := range loop.continues {
		c.program.code[patch].target = continuePC
	}
	c.loops = c.loops[:len(c.loops)-1]
	return nil
}

func (c *compiler) expr(expr model.Expr, path string) error {
	switch node := expr.(type) {
	case *model.Lit:
		c.emit(instruction{op: opPushConst, a: c.constant(node.Value)})
	case *model.Interp:
		return c.interp(node, path)
	case *model.Parenthesized:
		return c.expr(node.X, path+".expression")
	case *model.Ref:
		// `&$var` binds by value; the marker exists for printing and lint. An
		// index source still checks php's refusal of references into string
		// offsets, after its key converts.
		if idx, ok := modelutil.UnwrapParenthesized(node.X).(*model.Index); ok {
			if idx.Index == nil {
				return unsupported(path, "reference to an append index")
			}
			return c.index(idx, 4, path+".expression")
		}
		return c.expr(node.X, path+".expression")
	case *model.Var:
		if node.Const {
			c.emit(instruction{op: opLoadConst, a: c.slot(node.Name)})
			return nil
		}
		if nodeConst, ok := c.staticSlot(node.Name); ok {
			c.emit(instruction{op: opStaticLoad, a: nodeConst, name: node.Name})
			return nil
		}
		c.emit(instruction{op: opLoad, a: c.slot(node.Name)})
	case *model.ArrayLit:
		for i, item := range node.Items {
			if item.Key == nil {
				c.emit(instruction{op: opPushConst, a: c.constant(nil)})
			} else if err := c.expr(item.Key, fmt.Sprintf("%s.key[%d]", path, i)); err != nil {
				return err
			}
			if err := c.expr(item.Val, fmt.Sprintf("%s.value[%d]", path, i)); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opArray, a: len(node.Items)})
	case *model.Index:
		if node.Index == nil {
			return unsupported(path, "append index read")
		}
		flag := 0
		if c.quiet {
			// isset() and empty() govern the reads written in their argument.
			flag = 1
		}
		return c.index(node, flag, path)
	case *model.Binary:
		return c.binary(node, path)
	case *model.Unary:
		if node.Op == "++" || node.Op == "--" {
			return c.incDec(node, path)
		}
		if node.Op == "@" {
			c.emit(instruction{op: opSilencePush})
			if err := c.expr(node.X, path+".operand"); err != nil {
				return err
			}
			c.emit(instruction{op: opSilencePop})
			return nil
		}
		switch node.Op {
		case "!", "+", "-", "~":
		default:
			return unsupported(path, "unary operator %q", node.Op)
		}
		if err := c.expr(node.X, path+".operand"); err != nil {
			return err
		}
		c.emit(instruction{op: opUnary, name: node.Op})
	case *model.Coalesce:
		// Left stays on the stack when it is set; a null is dropped for Right.
		// The left compiles under the quiet flag: php asks __isset first and
		// calls __get only when it answers true, and every read on the way and
		// the read itself need the value, so none is the marked tail. An index
		// reads without the undefined-key warning php's ?? suppresses too:
		// $a['x']['y'] ?? $d evaluates $a['x'] on the way.
		enclosingQuiet, enclosingFinal := c.quiet, c.quietFinal
		c.quiet, c.quietFinal = true, false
		var err error
		if idx, ok := modelutil.UnwrapParenthesized(node.Left).(*model.Index); ok && idx.Index != nil {
			err = c.index(idx, 2, path+".left")
		} else {
			err = c.expr(node.Left, path+".left")
		}
		c.quiet, c.quietFinal = enclosingQuiet, enclosingFinal
		if err != nil {
			return err
		}
		c.emit(instruction{op: opDup})
		setJump := c.emit(instruction{op: opJumpNotNil, target: -1})
		c.emit(instruction{op: opPop})
		if err := c.expr(node.Right, path+".right"); err != nil {
			return err
		}
		c.program.code[setJump].target = len(c.program.code)
	case *model.Ternary:
		if err := c.expr(node.Cond, path+".cond"); err != nil {
			return err
		}
		c.emit(instruction{op: opDup})
		falseJump := c.emit(instruction{op: opJumpFalse, target: -1})
		if node.Then != nil {
			c.emit(instruction{op: opPop})
			if err := c.expr(node.Then, path+".then"); err != nil {
				return err
			}
		}
		endJump := c.emit(instruction{op: opJump, target: -1})
		c.program.code[falseJump].target = len(c.program.code)
		c.emit(instruction{op: opPop})
		if err := c.expr(node.Else, path+".else"); err != nil {
			return err
		}
		c.program.code[endJump].target = len(c.program.code)
	case *model.Call:
		if node.FirstClass {
			// `greet(...)` is the name as a value, resolved by the host the way a
			// call resolves it and a registered binding and a declared function
			// both answer and the result is a Closure.
			c.emit(instruction{op: opPushConst, a: c.constant(node.Name)})
			c.emit(instruction{op: opCallable, name: node.Fallback})
			return nil
		}
		if c.netHTTP && httpHandlerCall(node.Name) {
			return unsupported(path, "a net/http handler")
		}
		// func_get_args() reads the arguments of the call in flight. A compiled
		// frame seeds its declared parameters into slots and keeps no argument
		// list and an argument past the last parameter is not in the frame at
		// all; the whole program goes to the interpreter and answers
		// an empty list. runner.ScopeBuiltins names it and no other package does.
		//
		// The first-class form above reads no frame and is not refused: the
		// host resolves the name through the function table, which carries no
		// scope builtin and both engines report the same undefined function.
		if callNames(node, "func_get_args") {
			return unsupported(path, "func_get_args()")
		}
		switch node.Name {
		case "__phpx_varvar", "__phpx_varvar_set":
			// A variable variable names a scope slot at run time, which a
			// compiled frame's slot table cannot address. The whole program
			// falls back to the interpreter, which reads and writes the scope
			// by name.
			return unsupported(path, "variable variable")
		case "__phpx_generator", "__phpx_yield", "__phpx_yield_from":
			// A generator's body runs on a goroutine the interpreter's frame
			// machinery hands control to. The compiled VM has no seam to detach
			// a frame on, and a foreach over the generator walks no entries, so
			// the whole program falls back to the interpreter.
			return unsupported(path, "generator")
		case "compact":
			return c.compactCall(node, path)
		case "defer":
			if len(node.Args) != 1 {
				return unsupported(path, "defer() expects 1 argument")
			}
			if err := c.expr(node.Args[0], path+".arg[0]"); err != nil {
				return err
			}
			c.emit(instruction{op: opDefer})
			return nil
		}
		// isset() and empty() govern the property reads written in their
		// arguments: php asks __isset before __get and reads no magic body
		// under the flag. Compile those arguments marked, and mark the read
		// whose property is the whole argument for isset(), which __isset
		// alone answers.
		quiet, isset := quietCallName(node.Name)
		for i, argument := range node.Args {
			// opRef passes an output parameter to the binding as a setter for
			// the caller's variable, the way the interpreter emits __ref. A
			// function static has no frame slot for the setter to write.
			if variable, ok := modelutil.UnwrapParenthesized(argument).(*model.Var); ok &&
				modelutil.ByRefArg(node.Name, node.Fallback, i) {
				if _, isStatic := c.staticSlot(variable.Name); isStatic {
					return unsupported(fmt.Sprintf("%s.arg[%d]", path, i), "function static as an output parameter")
				}
				c.emit(instruction{op: opRef, a: c.slot(variable.Name)})
				continue
			}
			// An array the builtin writes in place resolves through its
			// container, which splits a copy that shares its storage before the
			// call.
			if modelutil.ArrayWriteArg(node.Name, node.Fallback, i) {
				if err := c.ensureContainer(argument, fmt.Sprintf("%s.arg[%d]", path, i)); err != nil {
					return err
				}
				continue
			}
			if quiet {
				enclosingQuiet, enclosingFinal := c.quiet, c.quietFinal
				c.quiet = true
				c.quietFinal = isset && quietFinalProp(argument)
				err := c.expr(argument, fmt.Sprintf("%s.arg[%d]", path, i))
				c.quiet, c.quietFinal = enclosingQuiet, enclosingFinal
				if err != nil {
					return err
				}
				continue
			}
			if err := c.expr(argument, fmt.Sprintf("%s.arg[%d]", path, i)); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opCall, a: len(node.Args), name: node.Name, extra: node.Fallback})
	case *model.New:
		// An anonymous class declares itself at the point of construction, and
		// the bytecode carries a class name and no declaration. Rejecting it
		// here delegates the whole program to the interpreter, which is
		// fallback every unsupported node takes; see docs/flatstack.md.
		if node.Decl != nil {
			return unsupported(path, "anonymous class")
		}
		dynamic := 0
		if node.ClassExpr != nil {
			// `new $cls(...)`: the class name is a runtime value, pushed
			// beneath the arguments; b tells opConstruct to pop it.
			if err := c.expr(node.ClassExpr, path+".class"); err != nil {
				return err
			}
			dynamic = 1
		}
		for i, argument := range node.Args {
			if err := c.expr(argument, fmt.Sprintf("%s.arg[%d]", path, i)); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opConstruct, a: len(node.Args), b: dynamic, name: node.Class})
	case *model.MethodCall:
		if err := c.expr(node.Base, path+".base"); err != nil {
			return err
		}
		if node.FirstClass {
			if err := c.methodName(node.Method, node.MethodExpr, path); err != nil {
				return err
			}
			c.emit(instruction{op: opCallable, b: 1})
			return nil
		}
		if c.netHTTP && httpHandlerMethod(node.Method) {
			return unsupported(path, "a net/http handler")
		}
		dynamic := 0
		if node.MethodExpr != nil {
			// `$obj->$m(...)`: the method name is a runtime value, pushed
			// between the receiver and the arguments; b tells opCallMethod to
			// pop it.
			if err := c.expr(node.MethodExpr, path+".method"); err != nil {
				return err
			}
			dynamic = 1
		}
		for i, argument := range node.Args {
			if err := c.expr(argument, fmt.Sprintf("%s.arg[%d]", path, i)); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opCallMethod, a: len(node.Args), b: dynamic, name: node.Method})
	case *model.Invoke:
		if err := c.expr(node.Callee, path+".callee"); err != nil {
			return err
		}
		if node.FirstClass {
			c.emit(instruction{op: opCallable})
			return nil
		}
		for i, argument := range node.Args {
			if err := c.expr(argument, fmt.Sprintf("%s.arg[%d]", path, i)); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opInvoke, a: len(node.Args)})
	case *model.StaticCall:
		class, err := c.resolveClass(node.Class)
		if err != nil {
			return err
		}
		if node.FirstClass {
			c.emit(instruction{op: opPushConst, a: c.constant(class)})
			if err := c.methodName(node.Method, node.MethodExpr, path); err != nil {
				return err
			}
			c.emit(instruction{op: opCallable, b: 1})
			return nil
		}
		dynamic := 0
		if node.MethodExpr != nil {
			// `Class::$m(...)`: the method name is a runtime value, pushed
			// beneath the arguments.
			if err := c.expr(node.MethodExpr, path+".method"); err != nil {
				return err
			}
			dynamic = 1
		}
		for i, argument := range node.Args {
			if err := c.expr(argument, fmt.Sprintf("%s.arg[%d]", path, i)); err != nil {
				return err
			}
		}
		c.emit(instruction{op: opCallStatic, a: len(node.Args), b: dynamic, name: class, extra: node.Method})
	case *model.StaticProp:
		if node.NameExpr != nil {
			return unsupported(path, "dynamic static property name")
		}
		class, err := c.resolveClass(node.Class)
		if err != nil {
			return err
		}
		c.emit(instruction{op: opStaticProp, name: class, extra: node.Name, b: boolInt(c.quiet)})
	case *model.PropAccess:
		if node.NameExpr != nil {
			return unsupported(path, "dynamic property name")
		}
		// The tail read the quiet flag marks is this one, and a property read
		// on the way to it needs its value, so the base chain compiles unmarked.
		final := c.quietFinal
		c.quietFinal = false
		err := c.expr(node.Base, path+".base")
		c.quietFinal = final
		if err != nil {
			return err
		}
		c.emit(instruction{op: opGetProperty, name: node.Name, b: boolInt(c.quiet), c: boolInt(final)})
	case *model.ClassConst:
		class, err := c.resolveClass(node.Class)
		if err != nil {
			return err
		}
		if node.NameExpr != nil {
			if err := c.expr(node.NameExpr, path+".name"); err != nil {
				return err
			}
			c.emit(instruction{op: opClassConstDynamic, name: class})
			return nil
		}
		c.emit(instruction{op: opClassConst, name: class, extra: node.Name})
	case *model.Cast:
		if err := c.expr(node.X, path+".operand"); err != nil {
			return err
		}
		c.emit(instruction{op: opCast, name: node.Type})
	case *model.AssignExpr:
		return c.assignExprValue(node, path)
	case *model.Include:
		return c.include(node, path)
	case *model.Closure:
		return c.closure(node, path)
	default:
		return unsupported(path, "expression %T", expr)
	}
	return nil
}

// closure compiles an anonymous function to the Go signature `func(...any) (any, error)`.
func (c *compiler) closure(node *model.Closure, path string) error {
	def := closureDef{thisSlot: -1}
	for i, param := range node.Params {
		paramPath := fmt.Sprintf("%s.param[%d]", path, i)
		switch {
		case param.Default != nil:
			// A default is an expression evaluated at call time in the scope of
			// the declaration, and no instruction runs on the path where the
			// argument is missing.
			return unsupported(paramPath, "closure parameter default")
		case param.ByRef:
			return unsupported(paramPath, "by-reference closure parameter")
		case param.Variadic:
			return unsupported(paramPath, "variadic closure parameter")
		}
		def.paramSlots = append(def.paramSlots, c.slot(param.Name))
	}
	for _, use := range node.Uses {
		if use.ByRef {
			// `use (&$x)` binds the enclosing variable itself, and a compiled
			// closure frame holds copies. Rejecting it sends the program to the
			// interpreter, and never compiles it silently as by-value.
			return unsupported(path, "by-reference capture use (&$%s)", use.Name)
		}
		def.captures = append(def.captures, c.slot(use.Name))
	}
	// A closure written in a method carries `$this` away with it, and a
	// `static function` declares that it does not. The interpreter drops the
	// class with the receiver and `self::` in a static closure resolves the
	// same way on both backends.
	if !node.Static && c.class != "" {
		def.thisSlot = c.slot("this")
	}

	jumpAround := c.emit(instruction{op: opJump, target: -1})
	def.entryPC = len(c.program.code)

	// The body is its own control-flow scope: a loop around the closure is not
	// one its `break` can leave, and a `return` in it returns from the closure.
	// `static $x` in the body stays unsupported: its bag counts per closure
	// value, which the shared per-node storage cannot express.
	enclosingLoops, enclosingClass := c.loops, c.class
	enclosingStatics, enclosingClosure := c.statics, c.inClosure
	enclosingQuiet, enclosingFinal := c.quiet, c.quietFinal
	c.loops = nil
	c.statics, c.inClosure = nil, true
	c.quiet, c.quietFinal = false, false
	if node.Static {
		c.class = ""
	}
	err := c.block(node.Body, path+".body")
	c.loops, c.class = enclosingLoops, enclosingClass
	c.statics, c.inClosure = enclosingStatics, enclosingClosure
	c.quiet, c.quietFinal = enclosingQuiet, enclosingFinal
	if err != nil {
		return err
	}
	c.emit(instruction{op: opPushConst, a: c.constant(nil)})
	c.emit(instruction{op: opReturn})
	c.program.code[jumpAround].target = len(c.program.code)

	c.program.closures = append(c.program.closures, def)
	c.emit(instruction{op: opClosure, a: len(c.program.closures) - 1})
	return nil
}

func (c *compiler) incDec(node *model.Unary, path string) error {
	switch target := node.X.(type) {
	case *model.Var:
		if nodeConst, ok := c.staticSlot(target.Name); ok {
			c.emit(instruction{op: opIncDecStatic, a: nodeConst, b: boolInt(node.Postfix), name: target.Name, extra: node.Op})
			return nil
		}
		c.emit(instruction{op: opIncDecLocal, a: c.slot(target.Name), b: boolInt(node.Postfix), name: node.Op})
	case *model.PropAccess:
		if target.NameExpr != nil {
			return unsupported(path, "dynamic property name")
		}
		if err := c.expr(target.Base, path+".base"); err != nil {
			return err
		}
		c.emit(instruction{op: opIncDecProp, b: boolInt(node.Postfix), name: target.Name, extra: node.Op})
	case *model.Index:
		if target.Index == nil {
			return unsupported(path, "increment append target")
		}
		if err := c.expr(target.Base, path+".base"); err != nil {
			return err
		}
		if err := c.expr(target.Index, path+".index"); err != nil {
			return err
		}
		c.emit(instruction{op: opIncDecIndex, b: boolInt(node.Postfix), name: node.Op})
	default:
		return unsupported(path, "increment target %T", node.X)
	}
	return nil
}

// interp compiles an interpolated string as a concatenation under PHP's string conversion.
func (c *compiler) interp(node *model.Interp, path string) error {
	if len(node.Parts) == 0 {
		c.emit(instruction{op: opPushConst, a: c.constant("")})
		return nil
	}
	if _, ok := node.Parts[0].(*model.Lit); !ok {
		c.emit(instruction{op: opPushConst, a: c.constant("")})
		if err := c.expr(node.Parts[0], path+".part[0]"); err != nil {
			return err
		}
		c.emit(instruction{op: opBinary, b: binConcat, name: "."})
	} else if err := c.expr(node.Parts[0], path+".part[0]"); err != nil {
		return err
	}
	for i, part := range node.Parts[1:] {
		if err := c.expr(part, fmt.Sprintf("%s.part[%d]", path, i+1)); err != nil {
			return err
		}
		c.emit(instruction{op: opBinary, b: binConcat, name: "."})
	}
	return nil
}

func (c *compiler) binary(node *model.Binary, path string) error {
	op := node.Op
	switch op {
	case "and":
		op = "&&"
	case "or":
		op = "||"
	}
	switch op {
	case "&&", "||":
		if err := c.expr(node.Left, path+".left"); err != nil {
			return err
		}
		jumpOp, constant := opJumpFalse, false
		if op == "||" {
			jumpOp, constant = opJumpTrue, true
		}
		branch := c.emit(instruction{op: jumpOp, target: -1})
		if err := c.expr(node.Right, path+".right"); err != nil {
			return err
		}
		c.emit(instruction{op: opTruthy})
		end := c.emit(instruction{op: opJump, target: -1})
		c.program.code[branch].target = len(c.program.code)
		c.emit(instruction{op: opPushConst, a: c.constant(constant)})
		c.program.code[end].target = len(c.program.code)
	case "instanceof":
		// A bare class name on the right names the class, and no constant to look
		// up and the compiler emits it as a string.
		if err := c.expr(node.Left, path+".left"); err != nil {
			return err
		}
		if name, ok := modelutil.UnwrapParenthesized(node.Right).(*model.Var); ok && name.Const {
			c.emit(instruction{op: opPushConst, a: c.constant(name.Name)})
		} else if err := c.expr(node.Right, path+".right"); err != nil {
			return err
		}
		c.emit(instruction{op: opBinary, b: binOpClass(node.Op), name: node.Op})
	case ".", "+", "-", "*", "/", "%", "**", "==", "!=", "<>", "===", "!==", "<", "<=", ">", ">=",
		"&", "|", "^", "<<", ">>", "<=>", "xor":
		if err := c.expr(node.Left, path+".left"); err != nil {
			return err
		}
		if err := c.expr(node.Right, path+".right"); err != nil {
			return err
		}
		c.emit(instruction{op: opBinary, b: binOpClass(node.Op), name: node.Op})
	default:
		return unsupported(path, "binary operator %q", node.Op)
	}
	return nil
}

// staticVar lowers `static $x [= expr][, $y ...];`. The bag is the same
// per-statement storage the interpreter uses, fetched live from the host and
// a recursive call sees the writes of the frame above it, and no copy.
// The initializers run only on the pass that finds the bag unseeded, which is
// once per function lifetime; after the statement, every reference to the
// declared names in this function compiles against the bag.
//
// The statement is only supported in a named function or method: at top level
// there is no function lifetime to persist across, and in a closure the bag
// counts per closure value, which is interpreter state the flat frame does
// not carry.
func (c *compiler) staticVar(node *model.StaticVar, path string) error {
	if c.statics == nil || c.inClosure {
		return unsupported(path, "statement *model.StaticVar outside a named function")
	}
	nodeConst := c.constant(node)
	c.emit(instruction{op: opStaticSeeded, a: nodeConst})
	seeded := c.emit(instruction{op: opJumpTrue, target: -1})
	for i, decl := range node.Vars {
		if decl.Default != nil {
			if err := c.expr(decl.Default, fmt.Sprintf("%s.static[%d]", path, i)); err != nil {
				return err
			}
		} else {
			c.emit(instruction{op: opPushConst, a: c.constant(nil)})
		}
		c.emit(instruction{op: opStaticStore, a: nodeConst, name: decl.Name})
	}
	c.program.code[seeded].target = len(c.program.code)
	for _, decl := range node.Vars {
		c.statics[decl.Name] = nodeConst
	}
	return nil
}

// staticSlot reports the constant-pool index of name's declaring static node, false when absent.
func (c *compiler) staticSlot(name string) (int, bool) {
	nodeConst, ok := c.statics[name]
	return nodeConst, ok
}

// resolveClass maps `self` and `static` to the enclosing class and refuses `parent`.
func (c *compiler) resolveClass(name string) (string, error) {
	switch name {
	case "self", "static":
		if c.class != "" {
			return c.class, nil
		}
	case "parent":
		return "", fmt.Errorf("flatstack: unsupported parent::, no inheritance at runtime")
	}
	return name, nil
}

// importsNetHTTP reports whether the program imports net/http.
func importsNetHTTP(ast *model.Program) bool {
	if ast == nil {
		return false
	}
	for _, stmt := range ast.Stmts {
		use, ok := stmt.(*model.Use)
		if !ok {
			continue
		}
		for _, imported := range use.Imports {
			if imported.Package == "net/http" {
				return true
			}
		}
	}
	return false
}

// httpHandlerCall reports whether a free call names a net/http call that takes a handler.
func httpHandlerCall(name string) bool {
	const area = `Runtime\Go\Net\HTTP\`
	if !strings.HasPrefix(name, area) {
		return false
	}
	return httpHandlerMethod(strings.TrimPrefix(name, area))
}

// httpHandlerMethod reports whether name is a net/http spelling that takes a handler.
func httpHandlerMethod(name string) bool {
	switch strings.ToLower(name) {
	case "handle", "handlefunc", "serve", "servetls", "listenandserve":
		return true
	}
	return false
}

func unsupported(path, format string, args ...any) error {
	return fmt.Errorf("flatstack: %s: unsupported %s", path, fmt.Sprintf(format, args...))
}

// callNames reports whether the call names fn, case-insensitively, including its fallback.
func callNames(node *model.Call, fn string) bool {
	return strings.EqualFold(strings.TrimPrefix(node.Name, "\\"), fn) ||
		strings.EqualFold(strings.TrimPrefix(node.Fallback, "\\"), fn)
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// quietCallName reports whether the call is isset() or empty(), and which.
func quietCallName(name string) (quiet, isset bool) {
	switch {
	case strings.EqualFold(strings.TrimPrefix(name, "\\"), "isset"):
		return true, true
	case strings.EqualFold(strings.TrimPrefix(name, "\\"), "empty"):
		return true, false
	}
	return false, false
}

// quietFinalProp reports whether arg ends on one property read, which isset() answers from __isset alone.
func quietFinalProp(arg model.Expr) bool {
	prop, ok := modelutil.UnwrapParenthesized(arg).(*model.PropAccess)
	return ok && prop.NameExpr == nil
}
