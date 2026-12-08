//go:build phpx

package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpx/runner"
)

const phpxFlatCoerceSource = `<?php
function takesString(string $v) { echo $v === "42" ? "string-ok\n" : "bad\n"; }
function takesInt(int $v) { echo $v === 42 ? "int-ok\n" : "bad\n"; }
function takesStrings(string ...$parts) { echo $parts === array("1", "2.5", "1") ? "variadic-ok\n" : "bad\n"; }

class Coerced {
    public function takesFloat(float $v) { echo $v === 4.5 ? "float-ok\n" : "bad\n"; }
}

takesString(42);
takesInt("42");
takesStrings(1, 2.5, true);
(new Coerced())->takesFloat("4.5");

try {
    takesInt("abc");
} catch (TypeError $e) {
    echo "TypeError\n";
}
`

// TestFlatStackCoercesTypedParameters pins that the bytecode engine binds a
// typed parameter the way the interpreter does: php's weak-mode conversion for
// a function, a method and each element of a variadic tail, and the TypeError
// the call php refuses raises.
func TestFlatStackCoercesTypedParameters(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	r := mustFlatNew(t, &out, rt.Options{})
	program, err := r.Load(phpxFlatCoerceSource)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	const want = "string-ok\nint-ok\nvariadic-ok\nfloat-ok\nTypeError\n"
	if got := out.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
