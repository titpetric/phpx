package run_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"

	pkg "github.com/titpetric/phpx/cmd/phpscript/run"
	"github.com/titpetric/phpx/config"
	"github.com/titpetric/phpx/internal/flags"
)

// TestRunInlineCode covers php -r: the program runs without a script file and
// the words after it arrive as $argv below "Standard input code".
func TestRunInlineCode(t *testing.T) {
	saved := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	runErr := pkg.Run(context.Background(), []string{"--", "first"}, config.Value(nil), &flags.Options{
		Code:    `echo 40 + 2, "\n"; echo $argv[1], "\n";`,
		CodeSet: true,
	})
	writer.Close()
	os.Stdout = saved
	if runErr != nil {
		t.Fatalf("Run: %v", runErr)
	}

	var out bytes.Buffer
	if _, err := io.Copy(&out, reader); err != nil {
		t.Fatal(err)
	}
	if out.String() != "42\nfirst\n" {
		t.Errorf("output = %q, want %q", out.String(), "42\nfirst\n")
	}
}

// TestRunInlineCodeEmpty accepts an empty program as php -r '' does.
func TestRunInlineCodeEmpty(t *testing.T) {
	if err := pkg.Run(context.Background(), nil, config.Value(nil), &flags.Options{CodeSet: true}); err != nil {
		t.Fatalf("Run: %v", err)
	}
}
