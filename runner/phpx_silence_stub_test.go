//go:build !phpx

package runner

import (
	"testing"
)

// TestPhpxSilenceStubBuilds pins that the untagged build compiles the @ hooks.
func TestPhpxSilenceStubBuilds(t *testing.T) {
	t.Parallel()
	rt, err := New(nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	rt.phpxSilenceEnter()
	rt.phpxSilenceLeave()
	rt.PhpxResetSilence()
}
