package testcmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	phpxrun "github.com/titpetric/phpx/cmd/phpscript/run"
	"github.com/titpetric/phpx/internal/flags"
)

type vendoredSuite struct {
	Dir   string
	Entry string
}

// vendoredSuitesFor answers the runner each named directory installs: a
// directory argument counts, not a fixture path, and a recursive root counts
// for the directory itself and not the trees below it. --json and --matrix
// suppress it: a matrix run compares fixtures across runtimes, so a fixture
// tree that ships a vendor/bin entry is not a suite to start.
func vendoredSuitesFor(opts Options, args []string) []vendoredSuite {
	if opts.JSON || opts.Matrix {
		return nil
	}
	dirs := args
	if len(dirs) == 0 {
		dirs = []string{"."}
	}
	seen := make(map[string]bool, len(dirs))
	var suites []vendoredSuite
	for _, arg := range dirs {
		dir := strings.TrimSuffix(arg, "/...")
		dir = strings.TrimSuffix(dir, string(filepath.Separator)+"...")
		if dir == "" || dir == "..." {
			dir = "."
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		abs, err := filepath.Abs(dir)
		if err != nil || seen[abs] {
			continue
		}
		seen[abs] = true
		for _, name := range []string{"phpunit", "pest"} {
			entry := filepath.Join("vendor", "bin", name)
			if info, err := os.Stat(filepath.Join(dir, entry)); err == nil && !info.IsDir() {
				suites = append(suites, vendoredSuite{Dir: dir, Entry: entry})
				break
			}
		}
	}
	return suites
}

// runVendored runs each suite through this process's interpreter from the suite's own directory, where the runner reads its configuration.
func runVendored(ctx context.Context, suites []vendoredSuite, opts Options) error {
	if len(suites) == 0 {
		return nil
	}
	globals := &flags.Options{Include: opts.Include, Verbose: opts.Verbose}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("vendored suite: %w", err)
	}
	defer func() { _ = os.Chdir(cwd) }()
	for _, suite := range suites {
		dir, err := filepath.Abs(suite.Dir)
		if err != nil {
			return fmt.Errorf("%s: %w", suite.Entry, err)
		}
		if err := os.Chdir(dir); err != nil {
			return fmt.Errorf("%s: %w", suite.Entry, err)
		}
		fmt.Printf("Suite: %s\n", suite.Entry)
		if err := phpxrun.Run(ctx, []string{suite.Entry}, opts.Config, globals); err != nil {
			return fmt.Errorf("%s: %w", suite.Entry, err)
		}
	}
	return nil
}
