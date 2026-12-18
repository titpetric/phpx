//go:build phpx

package flatstack_test

import (
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/titpetric/phpx/flatstack"
	"github.com/titpetric/phpx/internal/testutil"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/parser"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/runner/coverage"
)

// coverageSource exercises a loop, a branch and a function call, so the two
// engines place counters on more than a straight line.
const coverageSource = `<?php
function add(int $a, int $b): int { return $a + $b; }
$sum = 0;
for ($i = 0; $i < 3; $i++) {
	if ($i === 1) {
		$sum = add($sum, 10);
	} else {
		$sum = add($sum, $i);
	}
}
echo $sum;
`

// TestFlatCoverageMatchesRunner pins that the compiled engine and the
// interpreter mark the same statements with the same counts. A coverage run
// selects the compiled engine when the program installs no error handler, so
// the profile a suite writes is the one the interpreter would have written.
func TestFlatCoverageMatchesRunner(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(coverageSource)
	if err != nil {
		t.Fatal(err)
	}
	if err := flatstack.Supports(program); err != nil {
		t.Skipf("the engine declines the program: %v", err)
	}
	for _, mode := range []coverage.Mode{coverage.ModeAtomic, coverage.ModeCount} {
		flatBlocks, flatOut := coveredBlocks(t, true, program, mode)
		runBlocks, runOut := coveredBlocks(t, false, program, mode)
		if flatOut != runOut {
			t.Fatalf("%s: output flat=%q runner=%q", mode, flatOut, runOut)
		}
		if len(flatBlocks) == 0 {
			t.Fatalf("%s: the compiled run recorded no block", mode)
		}
		if got, want := renderBlocks(flatBlocks), renderBlocks(runBlocks); got != want {
			t.Errorf("%s: compiled profile differs from the interpreter's:\n got:\n%s\nwant:\n%s", mode, got, want)
		}
	}
}

func coveredBlocks(t *testing.T, flat bool, program *model.Program, mode coverage.Mode) ([]coverage.Block, string) {
	t.Helper()
	var out strings.Builder
	var rt *runner.Runtime
	if flat {
		rt = testutil.FlatRuntime(t, &out, runner.Options{})
	} else {
		rt = testutil.Runtime(t, &out, runner.Options{})
	}
	collector := coverage.NewMode(mode)
	rt.SetCoverage(collector)
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	collector.Seal()
	return collector.Blocks(), out.String()
}

func renderBlocks(blocks []coverage.Block) string {
	sorted := append([]coverage.Block(nil), blocks...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].File != sorted[j].File {
			return sorted[i].File < sorted[j].File
		}
		if sorted[i].StartLine != sorted[j].StartLine {
			return sorted[i].StartLine < sorted[j].StartLine
		}
		return sorted[i].EndLine < sorted[j].EndLine
	})
	var b strings.Builder
	for _, block := range sorted {
		b.WriteString(block.File)
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(block.StartLine))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(block.EndLine))
		b.WriteByte(' ')
		b.WriteString(strconv.Itoa(block.Count))
		b.WriteByte('\n')
	}
	return b.String()
}
