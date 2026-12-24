//go:build phpx

package runner

import (
	"testing"
)

// TestPhpxSilenceRestoresNestedLevels pins that @ saves and restores the
// error level in order, including a level set inside the expression.
func TestPhpxSilenceRestoresNestedLevels(t *testing.T) {
	t.Parallel()
	rt, err := New(nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	rt.PhpxSetErrorLevel(30719)
	rt.phpxSilenceEnter()
	if got := rt.PhpxErrorLevel(); got != 4437 {
		t.Fatalf("inside @ level = %d, want 4437", got)
	}
	rt.PhpxSetErrorLevel(22527)
	rt.phpxSilenceEnter()
	rt.phpxSilenceLeave()
	if got := rt.PhpxErrorLevel(); got != 22527 {
		t.Errorf("after inner @ level = %d, want 22527", got)
	}
	rt.phpxSilenceLeave()
	if got := rt.PhpxErrorLevel(); got != 30719 {
		t.Errorf("after outer @ level = %d, want 30719", got)
	}
	rt.PhpxResetSilence()
	if len(rt.phpxSilence) != 0 {
		t.Errorf("reset left %d saved levels", len(rt.phpxSilence))
	}
}
