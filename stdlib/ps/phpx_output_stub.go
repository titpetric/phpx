//go:build !phpx

package ps

// phpxResourceDump names no resource in the untagged build.
func phpxResourceDump(value any) (int64, string, bool) {
	return 0, "", false
}
