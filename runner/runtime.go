package runner

import (
	"context"
	"io"
	"io/fs"
	"os"
	"sync"
	"sync/atomic"
	"time"

	flatvm "github.com/titpetric/phpx/flatstack/engine"
	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner/coverage"
	"github.com/titpetric/phpx/runner/expr"
	"github.com/titpetric/phpx/telemetry"
)

// setVar routes a superglobal to the global binding, other names to the scope.
func (rt *Runtime) setVar(scope *Scope, name string, val any) {
	if rt.auto.Set(name, val) {
		scope.Unset(name)
		return
	}
	if rt.phpxDtors != nil && len(rt.phpxDtors.live) != 0 {
		rt.phpxSetVar(scope, name, val)
		return
	}
	scope.Set(name, val)
}

// Runtime executes parsed PHP statements and evaluates compiled expressions
// with registered functions, classes, constructors, and runtime state.
type Runtime struct {
	out        io.Writer
	outStack   []io.Writer
	flat       bool
	status     telemetry.State
	entrypoint string
	fileRoot   string
	observers  []Observer
	funcs      map[string]*funcEntry
	funcsFold  map[string]*funcEntry // lowercased name to the same entry
	userFns    map[string]struct{}
	// funcSites records the site of each user function declaration and a
	// second one can name the first the way PHP's fatal error does. userFns
	// alone cannot: a set holds no site. The message is the useful half.
	funcSites map[string]FuncSite
	// hoisted records the programs Run already hoisted, by node identity and
	// re-running a compiled program on the same runtime is idempotent and
	// raises no redeclaration error. Only the top-level Run entry consults it:
	// an include re-declaring a function is a real PHP error and keeps being one.
	//
	// The value is the filename it hoists under, and Fork
	// replays onto a sibling so it declares the same symbols.
	hoisted map[*model.Program]string
	classes map[string]*model.Class
	// classesFold, interfacesFold and constructorsFold key the same names
	// case-insensitively. A lookup pays a map access and no scan of the table.
	// A name registers in both; see lookupClass.
	classesFold      map[string]*model.Class
	interfacesFold   map[string]*model.InterfaceDecl
	constructorsFold map[string]*funcEntry

	// imported records the namespaces a program on this runtime opted into
	// with `use Namespace`, and a second import of one installs it no
	// further time. Nil until the first one; see UseNamespace.
	imported map[string]struct{}

	// interfaces holds the interface declarations hoist saw, keyed by name.
	// An interface is still no value and no constructor: the table exists so
	// Interface::CONST resolves through the name declaring the constant.
	// Implementing classes take nothing from it (docs/design.md).
	interfaces map[string]*model.InterfaceDecl

	// lazyGlobals binds one superglobal on its first read. The runtime installs
	// it once, and reads the request Context.Register bound; see Runtime.resolveAuto.
	lazyGlobals func(name string) any

	// Context.Register sets requestBound and resetExecution clears it.
	// lazyGlobals answers a superglobal only while requestBound holds.
	requestBound bool

	// SetContext sets contextBound. Register binds the request to a context a
	// host installed; a runtime no host touched still needs the derived one,
	// and leaves contextBound unset.
	contextBound bool

	// auto holds the request superglobals in fixed fields; see
	// phpval.AutoGlobals for why they are not globals map entries.
	auto phpval.AutoGlobals

	// sgScratch holds the superglobal containers this runtime rebuilds per
	// request (_SERVER, _ENV, _REQUEST, _FILES, argv), reused across
	// requests through model.Array.Reset so the buckets and slices a request
	// grew serve the next one. Scripts alias arrays by reference, but every
	// alias dies with its session; a Go binding that kept one across
	// requests broke the borrowed-arguments contract already.
	sgScratch map[string]*model.Array
	// hostFlat is the runtime's bytecode host, created on the first flat run;
	// see runFlat.
	hostFlat *flatHost

	// Env is the environment visible to PHP for this Runtime. New snapshots the
	// host environment so mutations remain local to a single request/runtime.
	Env map[string]string

	// constructors maps a class name to a Go constructor function and PHP's
	// `new Name` instantiates a native Go value in place of a model.Object. This
	// is the bridge for "bring your own type": a constructor like
	// func(ctx context.Context) (Storage, error) makes `$s = new Storage;`
	// behave like `s, err := NewStorage(ctx)` (the error surfaces as a throw).
	constructors map[string]*funcEntry
	// declOrder keeps the order classes were declared in, which is the order
	// php's get_declared_classes answers. A map cannot: a suite reads the list
	// before and after loading a file and takes the tail as the classes that
	// file declared, so the list may only ever grow at its end.
	declOrder   []string
	autoloaders []any
	classMap    *ClassMap
	// classSources are the PHP sources RegisterClassSource declared on demand.
	classSources []classSource
	includePath  string

	// phpxMethods memoizes the fork's magic-method lookups, by class and
	// spelling; see phpx_methods.go. Nil until the first lookup.
	phpxMethods map[phpxMethodKey]phpxMethodHit

	// phpxHookClasses records whether a class declares any property hook.
	// A class with none answers a property read without building a hook name
	// to look up. Nil until the first class that reaches a property.
	phpxHookClasses map[*model.Class]bool

	// ctx is the request/lifecycle context auto-injected into any registered
	// callable (constructor, method, function) whose first parameter is a
	// context.Context, mirroring vuego's wrapContextFunc. It lets PHP call
	// these symbols without supplying the context argument explicitly.
	//
	// bindContext derives it, nothing assigns it: SetContext records client
	// below, and set_time_limit and ignore_user_abort shape it. See
	// runtime_deadline.go.
	ctx context.Context

	// host is the context the host set, and ctx derives from it. client is
	// the connection a handler answers right now: host, until a handler
	// enters a request. connection_aborted() reads client and it survives
	// ignore_user_abort detaching ctx from the disconnect. inRequest reports
	// a request being live, which is when a binding's context derives from
	// client in place of ctx; see runtime_deadline.go and bindingContext.
	host      context.Context
	client    context.Context
	inRequest bool

	// stopCtx cancels ctx, which bindContext builds once per session and
	// never rebuilds; the timers below cancel through it and derive no new
	// context, because a binding that blocks parks on the one it holds.
	// ctxDone and clientDone are their Done channels, read once and kept so
	// the per-statement check is a select on a field. See
	// runtime_deadline.go.
	stopCtx     context.CancelFunc
	ctxDone     <-chan struct{}
	clientDone  <-chan struct{}
	scriptTimer *time.Timer
	timedOut    atomic.Bool
	timeLimit   time.Duration
	ignoreAbort bool
	watching    bool
	// deadlineArmed is whether any of the above can stop this run, refreshed
	// when one changes so the statement loop reads a field.
	deadlineArmed bool

	// prepare is how the host installed this runtime's bindings, recorded so
	// Fork can install them on a child the same way. Copying the tables is not
	// enough: a binding closes over its registering runtime and a copied one
	// reads and writes the parent. See SetPreparer.
	prepare func(*Runtime)

	// profile is the area mask this runtime's bindings install under and
	// that rerooting them later installs no area the mount left out. New sets
	// every area: a runtime nobody narrowed has the whole surface.
	profile Profile

	errorHandler func(error)
	include      IncludeFunc
	includeHooks map[string]func() (any, error)
	globals      map[string]any
	shutdown     []any

	// constants holds PHP constants (define()/named T_* etc.). Unlike globals,
	// constants are visible in every scope, including inside functions and
	// methods, matching PHP's constant semantics. Bare-identifier lookups that
	// miss the current scope fall back here (see Eval).
	constants    map[string]any
	frozenConsts map[string]any
	constsShared bool

	// frozenEnv snapshots Env the way frozenConsts snapshots constants: a
	// reset restores it and a putenv() belongs to the program that called it.
	// envShared marks Env as being the snapshot itself, which PutEnv copies
	// before its first write. Nil until FreezeStdlib, which leaves a CLI
	// runtime's Env mutable in place.
	frozenEnv map[string]string
	envShared bool

	// resets run inside resetExecution and a binding keeping separate state
	// attached to the runtime (the ob_* buffer stack) drops it when the runtime is
	// reset between programs. See OnReset.
	resets []func()
	// finishes run at the end of Run, after the shutdown functions and the
	// destructors. A binding that holds output a program left open (the ob_*
	// level stack) flushes it here, as php flushes at request shutdown. See
	// OnFinish.
	finishes []func()

	// echoScratch holds the decimal digits of an integer between echo writes.
	// A stack array cannot serve: the slice handed to io.Writer escapes, so
	// every echo of a counter allocated one. This buffer grows once and the
	// next echo reuses it.
	echoScratch []byte

	// opts holds runtime source root, working directory, and write policy.
	// opts.WorkDir is the one field a script can move, through chdir; workDirBase
	// is what the host configured and a reset session starts where the first one
	// did, and not wherever the last one wandered to.
	opts         Options
	workDirBase  string
	includeCache *IncludeCache
	included     []string

	// lookupScanned records that a Lookup has already considered parsing the
	// source root into the include cache and Lookup walks a tree that yielded
	// no result once, not once per symbol. See Runtime.scanTree.
	lookupScanned bool

	// symbols is the last index of the tree's free functions, held against the
	// include cache version symbolIndex built it at and binding a second
	// handler does not walk the application again. See Runtime.symbolIndex.
	symbols        *symbolTable
	symbolsVersion uint64

	// classConsts caches evaluated class constants (Class::NAME) per class.
	classConsts map[string]map[string]any

	// classStatics holds the live value of every `static $name` property, one
	// bag per class. Unlike a constant a static is mutable and shared and the
	// bag is the storage itself and no cache: the declaration's default seeds
	// it the first time a script touches the class, and every later read and
	// write of Class::$name resolves through it.
	classStatics map[string]map[string]any

	// funcStatics holds the live bindings of function-level `static $x`
	// declarations, one bag per StaticVar statement. The statement node's
	// address is the function identity: the parser builds the AST once, and
	// each `static` statement belongs to exactly one function body. Closures do
	// not use this table: each closure value holds its own bag on
	// closureEnv, which is PHP's per-instance static semantics.
	funcStatics map[*model.StaticVar]map[string]any

	exprCache *ExprCache
	compiled  map[model.Expr]*compiledExpr
	// concatParts caches the flattened operand list of a top-level `.`
	// expression by node identity, the way compiled caches programs: the
	// tree shape never changes, and reflattening it allocated a slice per
	// evaluation of every echo with a concatenation in it.
	concatParts map[*model.Binary][]model.Expr
	// fileDirs caches path.Dir per loaded filename; see Runtime.fileDir.
	fileDirs map[string]string

	// boxedStrings holds each magic constant and class name as an interface
	// value, boxed once; see Runtime.boxed.
	boxedStrings map[string]any
	helpers      map[string]func(...any) (any, error)

	// handlerPool holds the forks an http handler runs PHP on. See HandlerFunc.
	handlerPool     *Pool
	handlerPoolOnce sync.Once

	// envMu guards envFree, the free list of reusable evaluation environments,
	// and scopeFree, the free list of call scopes user-function invocations
	// reuse; maxFreeEnvs bounds both.
	envMu     sync.Mutex
	envFree   []*evalEnv
	scopeFree []*Scope

	// goMethods caches Go method resolution per (receiver type, spelled name):
	// the method index, its bound signature and whether it takes a context.
	// MethodByName plus the case-insensitive fallback plus Type() cost an
	// allocation per call otherwise, which a method loop pays per iteration.
	// The cache holds misses too and a probe does not rescan the method set.
	goMethods map[goMethodKey]goMethodInfo

	// goFields caches struct field resolution per (struct type, spelled
	// name), for the same reason goMethods exists: fieldByNameFold walks the
	// field set through two FieldByNameFunc closures on every property read
	// otherwise. A handler reads $r->method per request. The cache holds
	// misses too.
	goFields map[goMethodKey]goFieldInfo

	// phpxSites remembers where a Go error first surfaced; see phpx_errsite.go.
	phpxSites map[error]phpxSite

	// phpxOuter counts the enclosing loops a `break N` or `continue N` still
	// has to leave after the innermost one; see phpx_levels.go.
	phpxOuter int

	// phpxGotoLabel names the label a goto in flight is looking for.
	phpxGotoLabel string

	// phpxGuards and phpxQuiet serve __get, __set and isset(); see phpx_magicprop.go.
	phpxGuards []phpxGuard
	phpxQuiet  int
	// phpxQuietFinal is set when the isset() argument is one property read, which
	// php answers from __isset alone.
	phpxQuietFinal bool
	// phpxQuietEmpty is set when the empty() argument is one property read:
	// without __isset php does not call __get, and with it the value is read.
	phpxQuietEmpty bool

	// phpxSink receives the warnings PhpxWarning raises; see phpx_warning.go.
	phpxSink func(level int64, message, file string, line int)

	// phpxErrorLevel is the level error_reporting() answers and the mask an
	// unhandled warning is printed under; see phpx_warning.go.
	phpxErrorLevel int64

	// phpxSilence holds the error levels saved by the @ expressions in flight;
	// see phpx_silence.go.
	phpxSilence []int64

	// phpxErrorOut receives a printed warning; nil is the process error stream.
	phpxErrorOut io.Writer

	// phpxPending holds the classes hoist could not build yet; see phpx_defer.go.
	phpxPending map[*model.ClassDecl]*phpxPendingClass

	// phpxDtors is this program's destructor bookkeeping; see phpx_destruct.go.
	phpxDtors *phpxDtorState

	sourceSpans map[model.Stmt]model.SourceSpan

	// evalMeta holds the declaration metadata of the code each eval() call
	// site ran, keyed by the "<caller>(<line>) : eval()'d code" name its
	// declarations record, so reflection reads the attributes written in it.
	// The value is a phpxSourceMeta, named as any so the untagged build carries
	// the field without the phpx-only type; see phpx_attributes.go.
	evalMeta map[string]any
	// currentStmt is the statement exec is running, for the two telemetry
	// sites that attribute a span to a source line. The field holds the
	// statement and not the line because an interface keys sourceSpans:
	// storing the node is one word and resolving it through the map is a hash
	// of an interface, which belongs on the error and tracing paths and not on
	// every statement executed.
	currentStmt model.Stmt
	// phpxFlatLine is the line the bytecode engine published for the
	// instruction in flight, zero outside a flat run.
	phpxFlatLine int

	// coverage records executed statements when a host installed a collector
	// with SetCoverage. Nil means off, which is the only cost the common path
	// pays for it.
	coverage *coverage.Collector
	// coveredPrograms holds the programs a covered flat run counted. Shutdown
	// runs after the VM returns. The runtime reads their counters at the end
	// of Run.
	coveredPrograms []*flatvm.Program

	// preludeDone records that the runtime included Options.Include and it
	// installs the declarations that file holds once and redeclares none.
	// A runtime serves one request and this is once per request; ResetSession
	// clears it with everything else a reused runtime drops between them.
	preludeDone bool

	// frames is the stack of live interpreter frames, global frame first;
	// vmWalkers walk the live values of every flat VM now running.
	// Together with globals and classStatics they are the roots MemoryWalk
	// measures.
	frames    []*Scope
	frameSeq  uint64
	vmWalkers []func(yield func(any))

	memBase int64 // host request overhead, accounted by AccountRequest and the first walk
	// foldFootprint marks a bound request whose Context the first walk adds
	// to memBase; a script that never asks pays nothing for the walk.
	foldFootprint bool
	// infoSections are the blocks phpinfo() prints after the runtime's own,
	// contributed by whatever holds memory across requests.
	infoSections []namedInfoSection
	memUsage     int64            // cached result of the last MemoryWalk
	memPeak      int64            // high-water mark, refreshed at every walk
	memRealPeak  int64            // high-water mark of the Go heap's system bytes
	memReal      realUsageSamples // metric samples a real-usage read fills
	memVisit     *visitedSet      // walk working set, kept and cleared between walks
	memVMTotal   int64            // what a running flat VM's walker reported
	memTick      int              // statements since the last checkpoint walk
	memPending   int64            // shallow bytes host calls produced since the last walk
	memWalkAt    time.Time        // when a usage read last walked
	memWalkCost  time.Duration    // how long that walk took
}

// maxFreeEnvs bounds the per-Runtime free list of evaluation environments.
const maxFreeEnvs = 16

// envSizeHint presizes an evaluation environment's map to avoid its first rehashes.
const envSizeHint = 48

// scopeRef lets closures built once read the scope of the evaluation using them.
type scopeRef struct {
	scope *Scope
}

// evalEnv is a reusable expr environment: the helpers, plus per-expression keys.
type evalEnv struct {
	ref   *scopeRef
	env   map[string]any
	exprs map[string]model.Expr
	built bool
	// vars is the pooled slot buffer the closure engine reads variables
	// from, and cenv the reused carrier handed to expr.Run; both exist so
	// the slot path allocates nothing per evaluation.
	vars []any
	cenv expr.Env
}

// slots returns the pooled slot buffer sized to n, holding one evaluation's output.
func (st *evalEnv) slots(n int) []any {
	if cap(st.vars) < n {
		st.vars = make([]any, n)
	}
	st.vars = st.vars[:n]
	return st.vars
}

// SAPI returns the configured SAPI string.
func (rt *Runtime) SAPI() string {
	return rt.opts.SAPI
}

// Exit interrupts execution with a PHP exit status.
func (rt *Runtime) Exit(code int) error {
	return &ExitError{Code: code}
}

// Output returns the writer script output goes to. An active PushOutput makes
// that writer the innermost; it passes nothing on.
func (rt *Runtime) Output() io.Writer {
	if n := len(rt.outStack); n > 0 {
		return rt.outStack[n-1]
	}
	return rt.out
}

// emptyStdin is the state-free input stream a runtime without stdin reads.
type emptyStdin struct{}

func (emptyStdin) Read([]byte) (int, error) { return 0, io.EOF }

// stdlibFuncs, stdlibClasses and stdlibConsts presize the runtime tables the stdlib fills.
const (
	stdlibFuncs   = 384
	stdlibClasses = 48
	stdlibConsts  = 192
)

// New returns a Runtime writing echo output to w, os.Stdout by default.
func New(w io.Writer, opts Options) (*Runtime, error) {
	rt := newRuntime(w, opts)
	if opts.ClassMap != nil {
		rt.classMap = opts.ClassMap
		return rt, nil
	}
	if !opts.SkipClassMap {
		classMap, err := LoadClassMap(opts.RootFS, ClassMapName)
		if err != nil {
			return nil, err
		}
		rt.classMap = classMap
	}
	return rt, nil
}

func newRuntime(w io.Writer, opts Options) *Runtime {
	if w == nil {
		w = os.Stdout
	}
	if opts.Stdin == nil {
		opts.Stdin = emptyStdin{}
	}
	opts.WorkDir = cleanFSPath(opts.WorkDir)
	rt := &Runtime{
		out:              w,
		Env:              ScriptEnvironment(opts.Env),
		opts:             opts,
		profile:          ^Profile(0),
		includeCache:     NewIncludeCache(),
		funcs:            make(map[string]*funcEntry, stdlibFuncs),
		funcsFold:        make(map[string]*funcEntry, stdlibFuncs),
		userFns:          map[string]struct{}{},
		funcSites:        map[string]FuncSite{},
		hoisted:          map[*model.Program]string{},
		workDirBase:      opts.WorkDir,
		classes:          make(map[string]*model.Class, stdlibClasses),
		classesFold:      make(map[string]*model.Class, stdlibClasses),
		interfaces:       map[string]*model.InterfaceDecl{},
		interfacesFold:   map[string]*model.InterfaceDecl{},
		constructors:     make(map[string]*funcEntry, stdlibClasses),
		constructorsFold: make(map[string]*funcEntry, stdlibClasses),
		includePath:      ".",
		ctx:              context.Background(),
		host:             context.Background(),
		client:           context.Background(),
		globals:          map[string]any{},
		constants:        make(map[string]any, stdlibConsts),
		classConsts:      map[string]map[string]any{},
		classStatics:     map[string]map[string]any{},
		funcStatics:      map[*model.StaticVar]map[string]any{},
		exprCache:        NewExprCache(),
		sourceSpans:      map[model.Stmt]model.SourceSpan{},
		helpers: map[string]func(...any) (any, error){
			"__bool":       adapt(phpTruthy),
			"__concat":     adapt(helperConcat),
			"__pair":       adapt(helperPair),
			"__array":      adapt(helperArray),
			"__index":      adapt(helperIndex),
			"__cast":       adapt(helperCast),
			"__arith":      adapt(phpArith),
			"__cmp":        adapt(phpCompareResult),
			"__bit":        adapt(phpBitwise),
			"__bitnot":     adapt(phpBitNot),
			"__instanceof": adapt(phpInstanceOf),
			"__neg":        adapt(phpNegate),
		},
		memUsage: runtimeBaseline,
	}
	rt.lazyGlobals = rt.requestGlobal
	rt.registerCompiledTreeInfo()
	return rt
}

// FreezeStdlib snapshots constants and the environment after host registration.
func (rt *Runtime) FreezeStdlib() {
	rt.frozenConsts = rt.constants
	rt.constsShared = true
	rt.frozenEnv = rt.Env
	rt.envShared = true
}

// ResetSession prepares the runtime for another program: new output and stdin,
// empty globals and user declarations. Host functions and the caches stay.
func (rt *Runtime) ResetSession(out io.Writer, stdin io.Reader) {
	rt.resetExecution(out, stdin)
	// The closures a hoist installed have to come out of the function table
	// too, not just out of the name set. Leaving them behind made
	// function_exists answer for a function the reset session never declared,
	// and made the redeclaration check see the previous session's work as a
	// binding it must not shadow.
	for name := range rt.userFns {
		delete(rt.funcs, name)
		delete(rt.funcsFold, foldName(name))
	}
	clear(rt.userFns)
	clear(rt.funcSites)
	clear(rt.hoisted)
	rt.included = nil
	clear(rt.classes)
	clear(rt.classesFold)
	clear(rt.interfaces)
	clear(rt.interfacesFold)
}

// resetExecution drops the output of one program, keeping declarations for the next request.
func (rt *Runtime) resetExecution(out io.Writer, stdin io.Reader) {
	if out == nil {
		out = os.Stdout
	}
	rt.out = out
	rt.releaseOutput()
	// Bindings holding state attached to the runtime drop it with the output they
	// mirror: an ob_* level a program left open is its text and its level, and
	// both would read back in the next program.
	for _, reset := range rt.resets {
		reset()
	}
	// The next program starts unobserved the way a fresh runtime does. A
	// request that ended in StateError is not the next request's opening
	// status, which SetContext would otherwise publish.
	rt.status = ""
	if stdin == nil {
		stdin = emptyStdin{}
	}
	rt.opts.Stdin = stdin
	rt.opts.WorkDir = rt.workDirBase
	rt.preludeDone = false
	if rt.frozenEnv != nil {
		rt.Env = rt.frozenEnv
		rt.envShared = true
	}
	clear(rt.globals)
	rt.auto.Reset()
	rt.requestBound = false
	rt.foldFootprint = false
	// The scratch containers stay for the next Register, emptied now so a
	// reset session retains nothing of the last request's values.
	for _, arr := range rt.sgScratch {
		arr.Reset()
	}
	rt.shutdown = nil
	rt.autoloaders = nil
	// Dropped with the rest: an AST node held past the run that executed it
	// keeps the previous program's tree alive.
	rt.currentStmt = nil
	clear(rt.classConsts)
	clear(rt.classStatics)
	clear(rt.funcStatics)
	rt.entrypoint = ""
	rt.memBase = 0
	rt.memUsage = 0
	rt.memPeak = 0
	rt.memRealPeak = 0
	rt.clearWalkVisited()
	rt.memTick = 0
	rt.memPending = 0
	rt.memWalkAt = time.Time{}
	rt.memWalkCost = 0
	// The previous request's instances are gone with its frames; the
	// destructor bookkeeping holds no pointer into it.
	rt.phpxDtors = nil
	if rt.frozenConsts != nil {
		rt.constants = rt.frozenConsts
		rt.constsShared = true
	}
	// The constant table is the one the host froze again, which holds nothing
	// an opt-in area added. The next program's import runs the installer
	// again, and the memo of the areas it ran goes with the table.
	clear(rt.imported)
	clear(rt.evalMeta)
	rt.resetLimits()
}

// Reset is ResetSession plus parse caches and the maps keyed by AST node.
func (rt *Runtime) Reset(out io.Writer, stdin io.Reader) {
	rt.ResetSession(out, stdin)
	clear(rt.compiled)
	clear(rt.sourceSpans)
	rt.includeCache.Clear()
	rt.exprCache.Clear()
	// The tree a lookup indexed went with the include cache and the next one
	// parses it again, and resolves against nothing otherwise.
	rt.lookupScanned = false
	// The index is version-guarded and would rebuild itself, but it holds a
	// program pointer per symbol, which is the tree Reset exists to let go of.
	rt.symbols = nil
	rt.classMap.reset()
}

// SetContext installs the lifecycle context auto-injected into registered Go
// callables whose first parameter is a context.Context (constructors, methods,
// functions). Defaults to context.Background().
func (rt *Runtime) SetContext(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	// Recorded as the client, then derived: a limit already set survives a host
	// swapping the context, and the derived one is what everything else reads.
	rt.host, rt.client = ctx, ctx
	rt.clientDone = watchEnd(ctx)
	rt.bindContext()
	rt.contextBound = true
	for _, observer := range rt.observers {
		observer.UpdateStatus(rt.ctx, rt.status)
	}
}

// Context returns the configured lifecycle context.
func (rt *Runtime) Context() context.Context {
	return rt.ctx
}

// newScope creates a fresh Scope.
func (rt *Runtime) newScope() *Scope {
	return NewScope()
}

// scratchArray returns the reusable container under name, emptied and ready to refill.
func (rt *Runtime) scratchArray(name string) *model.Array {
	if arr, ok := rt.sgScratch[name]; ok {
		arr.Reset()
		return arr
	}
	if rt.sgScratch == nil {
		rt.sgScratch = map[string]*model.Array{}
	}
	arr := model.NewArray()
	rt.sgScratch[name] = arr
	return arr
}

// acquireScope returns a cleared pooled scope; pair it with releaseScope.
func (rt *Runtime) acquireScope() *Scope {
	rt.envMu.Lock()
	defer rt.envMu.Unlock()
	if n := len(rt.scopeFree) - 1; n >= 0 {
		scope := rt.scopeFree[n]
		rt.scopeFree[n] = nil
		rt.scopeFree = rt.scopeFree[:n]
		return scope
	}
	return NewScope()
}

func (rt *Runtime) releaseScope(scope *Scope) {
	rt.envMu.Lock()
	defer rt.envMu.Unlock()
	if len(rt.scopeFree) >= maxFreeEnvs {
		return
	}
	clear(scope.vars)
	clear(scope.deferred[:cap(scope.deferred)])
	scope.deferred = scope.deferred[:0]
	scope.args = nil
	scope.statics = nil
	scope.refs = nil
	rt.scopeFree = append(rt.scopeFree, scope)
}

// FS returns the configured source root (or nil).
func (rt *Runtime) FS() fs.FS { return rt.opts.RootFS }

// Stdin returns the input stream configured by the runtime host.
func (rt *Runtime) Stdin() io.Reader { return rt.opts.Stdin }

// WorkDir returns the working directory as an fs.FS path: "." for the root.
func (rt *Runtime) WorkDir() string { return rt.opts.WorkDir }

// WorkDirPath returns the working directory as getcwd() answers it.
func (rt *Runtime) WorkDirPath() string { return rootPath(rt.opts.WorkDir) }

// ResolvePath maps a script's path onto the source filesystem.
func (rt *Runtime) ResolvePath(p string) string { return rt.resolveFSPath(p) }

// SetWorkDir moves the working directory and reports whether it could. A
// relative path resolves against the current directory, an absolute path
// against the source root. Neither climbs out. The directory is per-runtime
// state and os.Chdir is never called; a path naming no directory returns false.
func (rt *Runtime) SetWorkDir(dir string) bool {
	target := rt.resolveFSPath(dir)
	if target == "" {
		target = "."
	}
	if rt.opts.RootFS != nil {
		info, err := fs.Stat(rt.opts.RootFS, target)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	rt.opts.WorkDir = target
	return true
}

// Database returns the provider named connections resolve through, or nil.
func (rt *Runtime) Database() model.DatabaseProvider { return rt.opts.Database }

// Mail returns the provider named mail servers resolve through, or nil.
func (rt *Runtime) Mail() model.MailProvider { return rt.opts.Mail }

// WritablePaths returns the configured writable path whitelist.
func (rt *Runtime) WritablePaths() []string { return append([]string(nil), rt.opts.WritablePaths...) }

// SetFileRoot records the directory the filesystem bindings resolve PHP paths under.
func (rt *Runtime) SetFileRoot(dir string) { rt.fileRoot = dir }

// FileRoot answers the directory the filesystem bindings resolve PHP paths under.
func (rt *Runtime) FileRoot() string { return rt.fileRoot }

// UploadFileMode returns the mode move_uploaded_file() sets on a stored upload,
// which is DefaultUploadFileMode unless the host configured one.
func (rt *Runtime) UploadFileMode() FileMode {
	if rt.opts.UploadFileMode == 0 {
		return DefaultUploadFileMode
	}
	return rt.opts.UploadFileMode
}

// IncludedFiles returns the cleaned dirFS filenames included by this runtime.
func (rt *Runtime) IncludedFiles() []string { return append([]string(nil), rt.included...) }

// IncludeFile evaluates path as PHP in a fresh scope, as `include` would.
func (rt *Runtime) IncludeFile(path string) (any, error) {
	return rt.includeFile(path, false, rt.newScope())
}

// RealMemoryUsage answers memory_get_usage(true): the Go heap's system bytes,
// read from the metric classes that sum to HeapSys, and never below the live
// estimate a walk answered.
func (rt *Runtime) RealMemoryUsage() int64 {
	n := int64(rt.memReal.read())
	// php never reports less real usage than the memory the script is using.
	if floor := rt.lastMemoryUsage(); n < floor {
		n = floor
	}
	if n > rt.memRealPeak {
		rt.memRealPeak = n
	}
	return n
}

// RealMemoryPeak answers memory_get_peak_usage(true).
func (rt *Runtime) RealMemoryPeak() int64 {
	rt.RealMemoryUsage()
	return rt.memRealPeak
}
