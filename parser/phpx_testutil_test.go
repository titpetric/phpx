package parser_test

import (
	"testing"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/parser"
)

// mustParse parses src, failing the test on a parse error; upstream's helper
// lives in the internal package the fork overrides.
func mustParse(t *testing.T, src string) *model.Program {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return prog
}
