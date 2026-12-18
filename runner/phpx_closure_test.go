//go:build phpx

package runner

import (
	"strings"
	"testing"
)

// TestPhpxClosureMethodExplicitInvoke covers php's Closure::__invoke(): a
// callable answers an explicit `->__invoke(...)` with the call it makes, for a
// closure literal and for a first-class callable over a declared function.
func TestPhpxClosureMethodExplicitInvoke(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := mustNew(t, &out, Options{})
	program, err := rt.Load(`<?php
$closure = function ($who) { return "closure " . $who; };
echo $closure->__invoke("one"), "\n";
class Holder { public function tag($who) { return "tag " . $who; } }
$method = (new Holder)->tag(...);
echo $method->__invoke("here"), "\n";
`)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := out.String(), "closure one\ntag here\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
