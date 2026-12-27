//go:build phpx

package phpx_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib"
)

// runFile writes src to a temp file, runs it as an entrypoint, and answers what
// the script wrote and what the runtime printed on its error stream.
func runFile(t *testing.T, src string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "warn.php"), []byte(src), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	var out, errOut strings.Builder
	rt := mustNew(t, &out, runner.Options{RootFS: os.DirFS(dir)})
	rt.PhpxSetErrorWriter(&errOut)
	stdlib.Register(rt)
	prog, err := rt.LoadFile("warn.php")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String(), errOut.String()
}

// TestWarningWithoutHandlerPrints pins php's cli line for a warning no handler
// takes: "PHP Warning:  <message> in <file> on line <n>" on the error stream.
// The expected line is what php 8.4 printed for the same source.
func TestWarningWithoutHandlerPrints(t *testing.T) {
	out, errOut := runFile(t, `<?php
$a = [];
$v = $a['missing'];
echo "after\n";`)

	if out != "after\n" {
		t.Errorf("stdout = %q, want %q", out, "after\n")
	}
	want := "PHP Warning:  Undefined array key \"missing\" in /warn.php on line 3\n"
	if errOut != want {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

// TestWarningReportingLevelGatesThePrint pins error_reporting(): it answers the
// level in force, and a level that leaves the warning out prints nothing.
func TestWarningReportingLevelGatesThePrint(t *testing.T) {
	out, errOut := runFile(t, `<?php
echo error_reporting(), "\n";
error_reporting(0);
$a = [];
$v = $a['k'];
error_reporting(E_ALL);
$w = $a['k'];
echo error_reporting(), "\n";`)

	if want := "30719\n30719\n"; out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	want := "PHP Warning:  Undefined array key \"k\" in /warn.php on line 7\n"
	if errOut != want {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

// TestHandlerReadsTheSite pins the file and the line a registered handler is
// called with, which php passes as the warning's own site.
func TestHandlerReadsTheSite(t *testing.T) {
	out, errOut := runFile(t, `<?php
set_error_handler(function (int $errno, string $message, string $file, int $line): bool {
    echo $errno, " ", $message, " ", $file, ":", $line, "\n";
    return true;
});
$a = [];
$v = $a['k'];`)

	want := "2 Undefined array key \"k\" /warn.php:7\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("stderr = %q, want nothing: a handler took the warning", errOut)
	}
}

// TestQuietFormsRaiseNothing pins that isset(), empty() and ?? read a missing
// key without a warning and without a printed line.
func TestQuietFormsRaiseNothing(t *testing.T) {
	out, errOut := runFile(t, `<?php
$a = [];
var_dump(isset($a['k']), empty($a['k']), $a['k'] ?? 'fb');`)

	if want := "bool(false)\nbool(true)\nstring(2) \"fb\"\n"; out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if errOut != "" {
		t.Errorf("stderr = %q, want nothing", errOut)
	}
}

// TestTriggerErrorPrintsWithoutHandler pins trigger_error's message on the
// error stream, at the line of the call, and its silence under a level that
// leaves it out. The expected lines are what php 8.4 printed.
func TestTriggerErrorPrintsWithoutHandler(t *testing.T) {
	out, errOut := runFile(t, `<?php
trigger_error("hello", E_USER_WARNING);
error_reporting(0);
trigger_error("quiet", E_USER_WARNING);
echo "done\n";`)

	if out != "done\n" {
		t.Errorf("stdout = %q, want %q", out, "done\n")
	}
	want := "PHP Warning:  hello in /warn.php on line 2\n"
	if errOut != want {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

// runFlatFile is runFile on the bytecode runtime, so an @ expression is
// exercised through the compiler's silence brackets.
func runFlatFile(t *testing.T, src string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "warn.php"), []byte(src), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	var out, errOut strings.Builder
	rt, err := runner.NewFlatStack(&out, runner.Options{RootFS: os.DirFS(dir)})
	if err != nil {
		t.Fatalf("new flat runtime: %v", err)
	}
	rt.PhpxSetErrorWriter(&errOut)
	stdlib.Register(rt)
	prog, err := rt.LoadFile("warn.php")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String(), errOut.String()
}

// TestAtSuppressesUnhandledWarning pins that `@expr` prints no warning for an
// unhandled diagnostic and restores error_reporting() afterwards, an exception
// or a nested @ expression included, on both engines. The expected stream is
// what php 8.4 prints for the same source.
func TestAtSuppressesUnhandledWarning(t *testing.T) {
	t.Parallel()
	src := `<?php
$a = [];
echo "A", @$a['k'], "B\n";
echo @(1 + "2x"), "\n";
try { @(function () { throw new RuntimeException("boom"); })(); } catch (RuntimeException $e) { echo "caught\n"; }
echo "C", @((@$a['one']) . (@$a['two'])), "D\n";
echo "E", $a['after'], "F\n";`
	wantOut := "AB\n3\ncaught\nCD\nEF\n"
	for name, run := range map[string]func(*testing.T, string) (string, string){
		"interpreter": runFile,
		"flatstack":   runFlatFile,
	} {
		out, errOut := run(t, src)
		if out != wantOut {
			t.Errorf("%s stdout = %q, want %q", name, out, wantOut)
		}
		wantErr := "PHP Warning:  Undefined array key \"after\" in /warn.php on line 7\n"
		if errOut != wantErr {
			t.Errorf("%s stderr = %q, want %q", name, errOut, wantErr)
		}
	}
}

// TestServedRequestDisplayErrorsWritesBody pins php's web display format: a
// warning in a served request lands in the response body when display_errors
// is on, and leaves it alone when the setting is off. The expected body is
// what php 8.4's built-in server printed for the same source.
func TestServedRequestDisplayErrorsWritesBody(t *testing.T) {
	src := `<?php
ini_set('display_errors', '1');
$a = [];
$v = $a['missing'];
ini_set('display_errors', '');
echo "after\n";`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "warn.php"), []byte(src), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	var out, errOut strings.Builder
	rt := mustNew(t, &out, runner.Options{RootFS: os.DirFS(dir), SAPI: "cgi-phpscript"})
	rt.PhpxSetErrorWriter(&errOut)
	stdlib.Register(rt)
	prog, err := rt.LoadFile("warn.php")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	want := "<br />\n<b>Warning</b>:  Undefined array key \"missing\" in <b>/warn.php</b> on line <b>4</b><br />\nafter\n"
	if out.String() != want {
		t.Errorf("body = %q, want %q", out.String(), want)
	}
	if errOut.String() != "" {
		t.Errorf("error stream = %q, want empty", errOut.String())
	}
}
