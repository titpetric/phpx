//go:build !phpx

package runner

import (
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
