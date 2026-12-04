//go:build phpx

package phpx_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/parser"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib"
)

// TestGetopt pins php 8.4's option parsing: short and long options, required
// and optional values, a repeated option accumulating, the rest index and the
// cases php leaves unparsed. Expected output is what php printed for each
// argument list.
func TestGetopt(t *testing.T) {
	t.Parallel()
	const src = `<?php
$rest = -1;
$opts = getopt('ab:c::', ['long', 'req:', 'opt::', 'opt2:'], $rest);
var_export($opts); echo "|", $rest, "\n";`
	cases := []struct {
		args []string
		want string
	}{
		{nil, "array (\n)|1\n"},
		{[]string{"-a", "-b", "val", "--long", "--req=1", "--opt", "--opt2=x", "rest1", "-c"}, "array (\n  'a' => false,\n  'b' => 'val',\n  'long' => false,\n  'req' => '1',\n  'opt' => false,\n  'opt2' => 'x',\n)|8\n"},
		{[]string{"-a", "-a"}, "array (\n  'a' => \n  array (\n    0 => false,\n    1 => false,\n  ),\n)|3\n"},
		{[]string{"-b", "1", "-b", "2"}, "array (\n  'b' => \n  array (\n    0 => '1',\n    1 => '2',\n  ),\n)|5\n"},
		{[]string{"-ab", "val"}, "array (\n  'a' => false,\n  'b' => 'val',\n)|3\n"},
		{[]string{"-abval"}, "array (\n  'a' => false,\n  'b' => 'val',\n)|2\n"},
		{[]string{"--", "--req=1"}, "array (\n)|2\n"},
		{[]string{"rest", "-a"}, "array (\n)|1\n"},
		{[]string{"-a", "-z", "-b", "1"}, "array (\n  'a' => false,\n  'b' => '1',\n)|5\n"},
		{[]string{"--nope", "--req=1"}, "array (\n  'req' => '1',\n)|3\n"},
		{[]string{"-b"}, "array (\n)|2\n"},
		{[]string{"--req"}, "array (\n)|2\n"},
		{[]string{"-b", "-a"}, "array (\n  'b' => '-a',\n)|3\n"},
		{[]string{"--opt", "val"}, "array (\n  'opt' => false,\n)|2\n"},
		{[]string{"-a", "-b"}, "array (\n  'a' => false,\n)|3\n"},
		{[]string{"--opt="}, "array (\n)|2\n"},
		{[]string{"-b="}, "array (\n  'b' => '',\n)|2\n"},
		{[]string{"-a=1"}, "array (\n  'a' => false,\n)|2\n"},
	}
	old := model.PhpxAnyByRef.Load()
	model.PhpxAnyByRef.Store(true)
	defer model.PhpxAnyByRef.Store(old)
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, tc := range cases {
		var out strings.Builder
		rt := mustNew(t, &out, runner.Options{})
		stdlib.Register(rt)
		ctx := runner.NewContext()
		ctx.Argv = append([]string{"script.php"}, tc.args...)
		ctx.SAPI = "cli"
		ctx.Register(rt)
		if err := rt.Run(program); err != nil {
			t.Fatalf("%v: run: %v", tc.args, err)
		}
		if got := out.String(); got != tc.want {
			t.Errorf("%v:\n got %q\nwant %q", tc.args, got, tc.want)
		}
	}
}
