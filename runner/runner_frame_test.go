package runner_test

import (
	"strings"
	"testing"
)

func TestFunctionCall(t *testing.T) {
	t.Parallel()

	t.Run("defaults", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
function f($name, $plain, $count = 3) {
	echo $name, "|", $count, "|", $plain === null ? "null" : "set";
}
f("ada", null);
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "ada|3|null"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("variadic", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
function g($name, ...$rest) {
	$n = 0;
	foreach ($rest as $value) { $n++; }
	echo $name, "|", $n;
}
g("ada");
echo "\n";
g("ada", "a", "b");
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "ada|0\nada|2"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("short", func(t *testing.T) {
		_, err := runGlobals(t, nil, `<?php
function h($name, $second, ...$rest) {
	echo $name, "|", $second === null ? "null" : "set", "|", count($rest);
}
h("ada");
`)
		if err == nil || !strings.Contains(err.Error(), "Too few arguments to function h(), 1 passed") {
			t.Fatalf("run error = %v, want ArgumentCountError for the missing parameter", err)
		}
	})

	t.Run("required after default", func(t *testing.T) {
		_, err := runGlobals(t, nil, `<?php
function f($name, $count = 3, $plain) {
	echo $name, $count, $plain;
}
f("ada");
`)
		if err == nil || !strings.Contains(err.Error(), "Too few arguments to function f(), 1 passed") ||
			!strings.Contains(err.Error(), "exactly 3 expected") {
			t.Fatalf("run error = %v, want php's too-few-arguments error", err)
		}
	})
}
