package lint_test

import (
	"testing"

	"github.com/titpetric/phpx/lint"
)

// phpx implements global and extends, and the two statements in this source
// lint clean where upstream reports each of them.
func TestFileAcceptsClassExtends(t *testing.T) {
	t.Parallel()
	src := `<?php
class Animal {
	function speak() { return "..."; }
}
class Dog extends Animal {
	function fetch() {
		global $ball;
		return $ball;
	}
}
function f() {
	GLOBAL $x;
}
`
	diags, err := lint.File("port.php", src)
	if err != nil {
		t.Fatalf("File returned an error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want none", diags)
	}
}

// Interface extends widens the declaration contract, which instanceof does
// follow and the interface form lints clean where the class form reports.
func TestFileAcceptsInterfaceExtends(t *testing.T) {
	t.Parallel()
	src := "<?php\ninterface Reader {\n\tfunction get($key);\n}\ninterface Store extends Reader {\n\tfunction put($key, $value);\n}\n"
	diags, err := lint.File("iface.php", src)
	if err != nil {
		t.Fatalf("File returned an error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want none", diags)
	}
}

// A magic method other than __construct and __invoke is never called
// implicitly (docs/design.md); a class relying on one holds dead code that
// reads as if something depended on the method. Both run lint clean.
func TestFileReportsMagicMethods(t *testing.T) {
	t.Parallel()
	src := `<?php
class Inject {
	public function __construct() {}
	public function __invoke() {}
	public function __call($name, $args) {
		return null;
	}
	public function __get($name) {
		return null;
	}
}
`
	diags, err := lint.File("magic.php", src)
	if err != nil {
		t.Fatalf("File returned an error: %v", err)
	}
	want := []string{
		`magic.php:5: magic method Inject::__call() is never called implicitly: only __construct and __invoke run; declare an explicit method (docs/design.md)`,
		`magic.php:8: magic method Inject::__get() is never called implicitly: only __construct and __invoke run; declare an explicit method (docs/design.md)`,
	}
	if len(diags) != len(want) {
		t.Fatalf("diagnostics = %v, want %d findings", diags, len(want))
	}
	for i, w := range want {
		if got := diags[i].String(); got != w {
			t.Errorf("diagnostic %d = %q, want %q", i, got, w)
		}
	}
}

// The fork enforces the abstract modifier: `new` on the class is a fatal and
// a method without a body is a fatal to call, so the advice upstream prints
// here would send an author the wrong way. Both spellings lint clean.
func TestFileReportsAbstract(t *testing.T) {
	t.Parallel()
	src := `<?php
abstract class Shape {
	abstract public function area();
	public function describe() {
		return "shape";
	}
}
class Circle {
	public function area() {
		return 1;
	}
}
`
	diags, err := lint.File("shape.php", src)
	if err != nil {
		t.Fatalf("File returned an error: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want none", diags)
	}
}

func TestFileReportsNestedFunctionDeclarations(t *testing.T) {
	t.Parallel()
	src := `<?php
function top() {
	function nested() {
		return 1;
	}
	return nested();
}
if (true) {
	function guarded() { return 2; }
}
`
	diags, err := lint.File("nested.php", src)
	if err != nil {
		t.Fatalf("File returned an error: %v", err)
	}
	want := []string{
		"nested.php:3: function nested() inside a block is never declared: only top-level functions run; hoist it to the file",
		"nested.php:9: function guarded() inside a block is never declared: only top-level functions run; hoist it to the file",
	}
	if len(diags) != len(want) {
		t.Fatalf("diagnostics = %v, want %d findings", diags, len(want))
	}
	for i, w := range want {
		if got := diags[i].String(); got != w {
			t.Errorf("diagnostic %d = %q, want %q", i, got, w)
		}
	}
}
