package runner

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestFlatHostReadsAQuietProperty reads a real property and a missing one
// through the bracket the bytecode engine uses for an isset()/empty()
// argument, and checks the quiet mode it entered is left behind.
func TestFlatHostReadsAQuietProperty(t *testing.T) {
	rt := &Runtime{}
	h := flatHost{runtime: rt}
	obj := &model.Object{Props: map[string]any{"x": int64(7)}}

	if got := h.GetPropertyQuiet(obj, "x", true); got != int64(7) {
		t.Fatalf("present property = %#v, want 7", got)
	}
	if got := h.GetPropertyQuiet(obj, "missing", true); got != nil {
		t.Fatalf("missing property = %#v, want nil", got)
	}
	if rt.phpxQuiet != 0 || rt.phpxQuietFinal {
		t.Fatalf("quiet mode left set: %d, %v", rt.phpxQuiet, rt.phpxQuietFinal)
	}
}
