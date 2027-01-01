package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"

	"github.com/titpetric/cli"

	"github.com/titpetric/phpx/config"
	"github.com/titpetric/phpx/internal/flags"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/runner/coverage"
	"github.com/titpetric/phpx/stdlib"
	mail "github.com/titpetric/phpx/stdlib/ps"
)

// Name is the command title.
const Name = "Run php script"

// stdinName is the name php gives a program it reads from standard input.
const stdinName = "Standard input code"

// NewCommand returns the run command on a copy of cfg. A later change to the
// configuration does not reach the run.
func NewCommand(cfg *config.Config, globals *flags.Options) *cli.Command {
	appConfig := config.Value(cfg)

	return &cli.Command{
		Name:  "run",
		Title: Name,
		Run: func(ctx context.Context, args []string) error {
			return Run(ctx, args, appConfig, globals)
		},
	}
}

// Run runs the script once, and again for every SIGHUP.
func Run(ctx context.Context, args []string, config config.Config, globals *flags.Options) error {
	if globals.CodeSet {
		// php -r <code>: the program is the argument, and the rest is $argv
		// below php's "Standard input code" name.
		return runOnce(ctx, "", globals.Code, ".", inlineCodeArgv(args), config, globals)
	}
	if len(args) == 0 {
		// php with no script reads the program from standard input, which is
		// how phpunit starts a worker for a test that runs in its own process.
		// It names the program "Standard input code", as php does.
		if data, err := io.ReadAll(os.Stdin); err == nil && len(data) > 0 {
			return runOnce(ctx, "", string(data), ".", []string{stdinName}, config, globals)
		}
		return errors.New("usage: phpscript <file.php>")
	}

	// The runtime resolves every path against RootFS, which cannot express a
	// path outside itself: cleanFSPath strips the leading slash and an
	// absolute path resolves against the working directory. Sandboxing is
	// the right default for an include inside a script, but not for the file
	// the user named on the command line. A script outside the working
	// directory roots the runtime at its directory instead.
	//
	// A path inside the working directory keeps today's behaviour, because PHP
	// resolves an include against the working directory and not the script
	// directory, and re-rooting every run would diverge from that.
	script, root, err := resolveEntrypoint(args[0])
	if err != nil {
		return err
	}

	for {
		generation, reloaded, stop := reloadScope(ctx)
		runErr := runOnce(generation, script, "", root, args, config, globals)
		stop()

		// A reload replaces the generation and its error together. The reload
		// ends the script; that ending is no failure of the run. Anything else
		// is the end of the run.
		if ctx.Err() != nil || !reloaded() {
			return runErr
		}
	}
}

func reloadScope(ctx context.Context) (context.Context, func() bool, func()) {
	generation, cancel := context.WithCancel(ctx)

	hangup := make(chan os.Signal, 1)
	signal.Notify(hangup, syscall.SIGHUP)

	var seen atomic.Bool
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-hangup:
			seen.Store(true)
			cancel()
		case <-generation.Done():
		}
	}()

	stop := func() {
		signal.Stop(hangup)
		cancel()
		<-done
	}
	return generation, seen.Load, stop
}

// runOnce runs one generation from a fresh runtime, dropped on return.
func runOnce(ctx context.Context, script, source, root string, argv []string, config config.Config, globals *flags.Options) error {
	options := config.Runner
	if err := options.Check(); err != nil {
		return err
	}
	options.SAPI = "cli"
	options.RootFS = os.DirFS(root)
	// The fork roots the CLI at the host filesystem, where php's own cwd and
	// absolute includes live; an upstream build keeps the sandbox.
	if rootFS, workDir, coverRoot, ok := phpxRunRoot(root); ok {
		options.RootFS = rootFS
		options.WorkDir = workDir
		root = coverRoot
		if script != "" {
			script = phpxEntrypoint(argv[0])
		}
	}
	options.Stdin = os.Stdin
	options.Include = globals.Include
	// A CLI run reads the process environment, plus the configuration's
	// additions. runner.ScriptEnvironment holds the infrastructure
	// variables back.
	options.Env = append(append([]string{}, os.Environ()...), config.Env...)
	// The mail servers the script can name are the ones the configuration
	// named. Without names, mail() and `new Mail` refuse catchably.
	options.Mail = mail.NewProvider(config.Mail)
	// A coverage run selects the flat engine too: it compiles a covered
	// program and records its counts when the program installs no error
	// handler, and the interpreter runs the whole program otherwise. The
	// fallback is atomic, so a program the compiler refuses still runs.
	newRuntime := runner.New
	if config.Flatstack.Enabled || globals.Covering() {
		newRuntime = runner.NewFlatStack
	}
	rt, err := newRuntime(os.Stdout, options)
	if err != nil {
		return err
	}
	// The signal context sends Ctrl-C and reload signals to the script. A
	// binding that blocks - a server parked in wait() - is waiting on this.
	rt.SetContext(ctx)

	var collector *coverage.Collector
	if globals.Covering() {
		collector = coverage.NewMode(globals.CoverageMode())
		rt.SetCoverage(collector)
	}

	var prog *model.Program
	if source != "" || globals.CodeSet {
		// php names an inline -r program "Command line code" in diagnostics
		// while keeping "Standard input code" in $argv[0] and PHP_SELF.
		name := argv[0]
		if globals.CodeSet {
			name, source = inlineCodeSource(name, source)
		}
		rt.PhpxSetEntrypoint(name)
		prog, err = rt.LoadNamed(name, source)
	} else {
		prog, err = rt.LoadFile(script)
	}
	if err != nil {
		return err
	}

	stdlib.Register(rt)
	stdlib.RegisterFS(rt, root)

	// The php CLI fills $argv the same way. It holds the script name from the
	// command line, plus the arguments after it.
	reqCtx := runner.NewContext()
	reqCtx.Argv = argv
	reqCtx.SAPI = "cli"
	// php's cli SAPI names the script under PHP_SELF and the three keys beside
	// it, and stamps the request time; PHPUnit reads PHP_SELF before it starts.
	reqCtx.PhpxSetCLIServer(argv[0])
	reqCtx.Register(rt)

	runErr := rt.Run(prog)
	// writeCoverage runs whatever the script ended with. A run that failed
	// halfway is exactly the run whose coverage is worth reading.
	if coverErr := writeCoverage(collector, globals, root); coverErr != nil {
		return coverErr
	}
	return runErr
}

func writeCoverage(collector *coverage.Collector, globals *flags.Options, root string) error {
	if collector == nil {
		return nil
	}
	source := func(file string) []string {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return nil
		}
		return strings.Split(string(data), "\n")
	}
	blocks := coverage.Columns(collector.Blocks(), source)
	name, err := globals.WriteCoverProfile(blocks)
	if err != nil {
		return err
	}
	switch globals.Cover {
	case coverage.ModeFunc:
		return coverage.WriteReport(os.Stderr, coverage.FuncRows(blocks, collector.Functions(), collector.Files()))
	case coverage.ModeFile:
		return coverage.WriteReport(os.Stderr, coverage.FileRows(blocks, collector.Files()))
	default:
		if globals.Verbose {
			fmt.Fprintf(os.Stderr, "coverage: %.1f%% of statements, written to %s\n", coverage.Percent(blocks), name)
		}
	}
	return nil
}

func resolveEntrypoint(arg string) (script, root string, err error) {
	absolute, err := filepath.Abs(arg)
	if err != nil {
		return "", "", fmt.Errorf("resolve %s: %w", arg, err)
	}
	workdir, err := filepath.Abs(".")
	if err != nil {
		return "", "", fmt.Errorf("resolve working directory: %w", err)
	}
	relative, err := filepath.Rel(workdir, absolute)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return filepath.Base(absolute), filepath.Dir(absolute), nil
	}
	return filepath.ToSlash(relative), ".", nil
}
