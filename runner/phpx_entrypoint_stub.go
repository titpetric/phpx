//go:build !phpx

package runner

// PhpxSetEntrypoint answers the untagged build with its path-rooted name.
func (rt *Runtime) PhpxSetEntrypoint(name string) {
	rt.UpdateFilename(name)
}
