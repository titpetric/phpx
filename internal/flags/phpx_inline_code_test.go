package flags_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/titpetric/phpx/internal/flags"
)

// TestInlineCode covers php's -r: Pre takes the program off the argument list
// and routes the rest through the run command as its $argv.
func TestInlineCode(t *testing.T) {
	opts, remaining, err := flags.Pre([]string{"-r", "echo 1;", "first", "-v"})
	if err != nil {
		t.Fatalf("Pre: %v", err)
	}
	if !opts.CodeSet || opts.Code != "echo 1;" {
		t.Errorf("code = %q set = %v, want %q and true", opts.Code, opts.CodeSet, "echo 1;")
	}
	want := []string{"run", "--", "first", "-v"}
	if !reflect.DeepEqual(remaining, want) {
		t.Errorf("remaining = %v, want %v", remaining, want)
	}

	if _, _, err := flags.Pre([]string{"-r"}); err == nil || !strings.Contains(err.Error(), "-r") {
		t.Errorf("Pre(-r) err = %v, want one naming -r", err)
	}
}

// TestInlineCodeSplit keeps the words after -r whole, so the program is never
// mistaken for a script path.
func TestInlineCodeSplit(t *testing.T) {
	args := []string{"-r", "echo 1;", "first", "second"}
	head, script := flags.Split(args, func(string) bool { return false })
	if !reflect.DeepEqual(head, args) || len(script) != 0 {
		t.Errorf("Split = %v, %v, want %v and none", head, script, args)
	}
}
