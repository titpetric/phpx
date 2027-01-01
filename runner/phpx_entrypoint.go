//go:build phpx

package runner

// PhpxSetEntrypoint names the running program without a path on disk, as php
// spells the code from -r and the program read from standard input.
func (rt *Runtime) PhpxSetEntrypoint(name string) {
	rt.entrypoint = name
}
