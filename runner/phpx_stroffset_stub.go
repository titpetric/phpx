//go:build !phpx

package runner

import (
	"fmt"

	flatvm "github.com/titpetric/phpx/flatstack/engine"
	"github.com/titpetric/phpx/model"
)

// PhpxStringOffsetStrict reports false on the untagged build, which keeps upstream's string reads.
func PhpxStringOffsetStrict() bool { return false }

// phpxStringOffset writes no string offset untagged.
func (rt *Runtime) phpxStringOffset(_ *model.Index, _ any, _ any, _ string, _ any, _ *Scope) (any, bool, error) {
	return nil, false, nil
}

// phpxIndexError raises no string offset error untagged.
func (rt *Runtime) phpxIndexError(_, _ any) error { return nil }

// phpxStringOffsetAssignTo stores no string offset untagged.
func (rt *Runtime) phpxStringOffsetAssignTo(_ *model.Index, _ any, _ any, _ *Scope) (any, bool, error) {
	return nil, false, nil
}

// phpxStringOffsetReadOpError refuses no string offset read untagged.
func (rt *Runtime) phpxStringOffsetReadOpError(_ any, _ *model.Index, _ *Scope, _ string) (bool, error) {
	return false, nil
}

// phpxUnsetStringOffsetError refuses no string offset unset untagged.
func phpxUnsetStringOffsetError(_ any) error { return nil }

// phpxFlatStringOffsetSet keeps upstream's refusal for the bytecode engine untagged.
func (rt *Runtime) phpxFlatStringOffsetSet(s string, key, value any, appendValue bool, op string, byRef bool) (string, any, error) {
	if appendValue {
		return s, nil, fmt.Errorf("assign: cannot append to %T; a binding whose result is appended to must return *model.Array", s)
	}
	return s, nil, fmt.Errorf("assign: target is not an array")
}

// phpxFlatStringOffsetRef checks no string offset reference untagged.
func (rt *Runtime) phpxFlatStringOffsetRef(_, _ any) error { return nil }

// phpxFlatStringOffsetIncDec checks no string offset increment untagged.
func (rt *Runtime) phpxFlatStringOffsetIncDec(_, _ any) error { return nil }

// IndexRef checks no string offset reference untagged.
func (h flatHost) IndexRef(_, _ any) error { return nil }

// IndexIncDec checks no string offset increment untagged.
func (h flatHost) IndexIncDec(_, _ any) error { return nil }

// stringSetIndex keeps upstream's string refusal untagged.
func (h flatHost) stringSetIndex(s string, key, value any, appendValue bool, op string, byRef bool) (flatvm.IndexResult, error) {
	next, stored, err := h.runtime.phpxFlatStringOffsetSet(s, key, value, appendValue, op, byRef)
	if err != nil {
		return flatvm.IndexResult{}, err
	}
	if next == s {
		return flatvm.IndexResult{Stored: stored}, nil
	}
	return flatvm.IndexResult{Replacement: next, Stored: stored}, nil
}
