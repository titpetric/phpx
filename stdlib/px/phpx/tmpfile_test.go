//go:build phpx

package phpx

import (
	"io"
	"os"
	"testing"

	"github.com/titpetric/phpx/runner"
)

func TestTmpfileNamesItsPath(t *testing.T) {
	rt := mustNew(t, io.Discard, runner.Options{})
	registerTmpfile(rt)
	fn, _ := rt.Callable("tmpfile")
	h, err := fn()
	if err != nil {
		t.Fatal(err)
	}
	f, ok := h.(interface {
		Name() string
		Close() error
	})
	if !ok {
		t.Fatalf("tmpfile gave %T", h)
	}
	// php leaves the file on disk while the handle is open; fclose removes it.
	if _, err := os.Stat(f.Name()); err != nil {
		t.Fatalf("the file should exist while the handle is open: %v", err)
	}
	_ = os.Remove(f.Name())
	_ = f.Close()
}

func TestUmaskRestores(t *testing.T) {
	rt := mustNew(t, io.Discard, runner.Options{})
	registerTmpfile(rt)
	fn, _ := rt.Callable("umask")
	first, _ := fn()
	second, _ := fn()
	if first != second {
		t.Fatalf("reading the mask changed it: %v then %v", first, second)
	}
}
