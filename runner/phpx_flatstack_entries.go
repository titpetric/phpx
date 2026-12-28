package runner

import (
	flatvm "github.com/titpetric/phpx/flatstack/engine"
)

// phpxHostEntries walks a host iterator such as DOMNodeList for foreach.
func phpxHostEntries(value any) ([]flatvm.Entry, bool) {
	it, ok := value.(PhpxHostIterator)
	if !ok {
		return nil, false
	}
	var entries []flatvm.Entry
	_ = phpxForeachHost(it, func(key, value any) bool {
		entries = append(entries, flatvm.Entry{Key: key, Value: value})
		return true
	})
	return entries, true
}
