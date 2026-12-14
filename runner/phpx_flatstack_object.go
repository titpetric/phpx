//go:build phpx

package runner

import (
	"github.com/titpetric/phpx/flatstack/engine"
	"github.com/titpetric/phpx/model"
)

// objectIndex reads `$object[$key]` for a script object holding an ArrayAccess
// surface, the way the interpreter reads it.
func (h flatHost) objectIndex(obj *model.Object, index any) (any, bool) {
	if _, has := phpxMethod(obj, "offsetGet"); !has {
		return nil, false
	}
	v, err := h.runtime.phpxOffset("get", obj, index)
	if err != nil {
		return nil, true
	}
	return v, true
}

// objectEntries walks a Traversable script object for foreach, answering false
// for one that is neither an Iterator nor an IteratorAggregate.
func (h flatHost) objectEntries(obj *model.Object) ([]engine.Entry, bool) {
	var entries []engine.Entry
	done, err := h.runtime.PhpxIterate(obj, func(key, value any) bool {
		entries = append(entries, engine.Entry{Key: key, Value: value})
		return true
	})
	if err != nil || !done {
		return nil, false
	}
	return entries, true
}
