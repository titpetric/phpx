//go:build phpx

package ps

import "github.com/titpetric/phpx/runner"

// phpxResourceDump names a resource the way php's var_dump, var_export and
// print_r do. An ordinary stream answers "stream"; a context names its own
// type, and a closed handle answers "Unknown". ok is false for every other
// value, which leaves the writer's own walk in charge.
func phpxResourceDump(value any) (id int64, kind string, ok bool) {
	if !runner.PhpxIsResource(value) {
		return 0, "", false
	}
	kind = "stream"
	if named, named_ok := value.(interface{ PhpxResourceType() string }); named_ok {
		kind = named.PhpxResourceType()
	}
	if runner.PhpxResourceClosed(value) {
		kind = "Unknown"
	}
	return runner.PhpxResourceID(value), kind, true
}
