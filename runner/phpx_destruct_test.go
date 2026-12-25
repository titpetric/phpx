//go:build phpx

package runner

import (
	"strings"
	"testing"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/parser"
)

// phpxDestructSource is the table phpx/testdata/classes/destruct.phpt settles
// against php, cut to the cases the Go seam is responsible for. The fixture is
// the claim; this is what names it.
const phpxDestructSource = `<?php
class P {
	public $n;
	function __construct($n) { $this->n = $n; echo " new ", $n; }
	function __destruct() { echo " drop ", $this->n; }
}
class C extends P {}
function makes() { $local = new P("local"); return new P("returned"); }
$kept = makes();
$b = new P("b"); $b = new P("c");
unset($b);
(new P("temp"));
`

// TestPhpxDestructRuns holds the interpreter's answer to the fixture: a frame
// that returns destroys what it held, a write over a variable destroys the old
// value, and a statement whose value nobody keeps destroys it.
func TestPhpxDestructRuns(t *testing.T) {
	t.Parallel()
	prog, err := parser.ParseFileOptions("main.php", phpxDestructSource, parser.Options{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := mustNew(t, &out, Options{})
	rt.UpdateFilename("main.php")
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	want := " new local new returned drop local new b new c drop b drop c new temp drop temp" +
		" drop returned"
	if got := out.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// TestPhpxDestructTemporaryReceiver holds that a method call on a temporary
// receiver destroys it when the call returns, while a receiver in a variable
// stays alive until the variable goes.
func TestPhpxDestructTemporaryReceiver(t *testing.T) {
	t.Parallel()
	src := `<?php
class D {
    public $n;
    function __construct($n) { $this->n = $n; }
    function __destruct() { echo " drop ", $this->n; }
    function touch() { echo " touch ", $this->n; return $this; }
}
function make($n) { return new D($n); }
make("call")->touch();
$held = new D("held");
$held->touch();
unset($held);
`
	prog, err := parser.ParseFileOptions("main.php", src, parser.Options{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := mustNew(t, &out, Options{})
	rt.UpdateFilename("main.php")
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	want := " touch call drop call touch held drop held"
	if got := out.String(); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// TestPhpxDestructReleasesTheOrderingSlot guards the memory the ordering list
// held: a destroyed instance leaves its slot nil and the live and index maps,
// so a suite that constructs one per test does not keep the test's graph.
func TestPhpxDestructReleasesTheOrderingSlot(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := mustNew(t, &out, Options{})
	class := &model.Class{Name: "P", Methods: map[string]*model.FuncDecl{
		"__destruct": {Class: "P", Name: "__destruct"},
	}}
	obj := model.NewObject(class)
	rt.phpxTrackInstance(obj)
	state := rt.phpxDtors
	if len(state.order) != 1 || state.order[0] != obj || len(state.live) != 1 || len(state.index) != 1 {
		t.Fatalf("tracked state: order=%d live=%d index=%d", len(state.order), len(state.live), len(state.index))
	}
	if err := rt.phpxDestroy(obj); err != nil {
		t.Fatalf("destroy: %v", err)
	}
	if state.order[0] != nil {
		t.Fatalf("the ordering slot still holds the instance")
	}
	if len(state.live) != 0 || len(state.index) != 0 {
		t.Fatalf("state still holds the instance: live=%d index=%d", len(state.live), len(state.index))
	}
}

// TestPhpxDestructDeclinesTheEngine pins that the bytecode engine leaves a
// program declaring a destructor to the interpreter, which is where the
// destructor runs.
func TestPhpxDestructDeclinesTheEngine(t *testing.T) {
	t.Parallel()
	prog, err := parser.ParseFileOptions("main.php", phpxDestructSource, parser.Options{})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := mustFlatNew(t, &out, Options{})
	rt.UpdateFilename("main.php")
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := out.String(); !strings.Contains(got, "drop temp") {
		t.Fatalf("output = %q, want the destructor's drops", got)
	}
}
