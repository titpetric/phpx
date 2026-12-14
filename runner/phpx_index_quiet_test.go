//go:build phpx

package runner

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestPhpxIndexWarnQuiet pins that a read inside isset(), empty() or ?? raises
// no warning: the quiet bracket governs it.
func TestPhpxIndexWarnQuiet(t *testing.T) {
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	rt.PhpxSetWarningSink(func(_ int64, message string) {
		got = append(got, message)
	})

	array := model.NewArray()
	rt.phpxQuietEnter(false)
	rt.phpxIndexWarn(array, "k")
	rt.phpxQuietLeave()
	rt.phpxIndexWarn(array, "k")

	want := []string{`Undefined array key "k"`}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("warnings = %q, want %q", got, want)
	}
}
