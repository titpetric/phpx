//go:build !phpx

package runner

// phpxInstallEnv answers the untagged build's helper set: the tail read of an
// isset() argument is the ordinary property read there.
func (rt *Runtime) phpxInstallEnv(env map[string]any, ref *scopeRef) {
	env["__getfinal"] = adapt(rt.helperGet(ref))
	env["__getempty"] = adapt(rt.helperGet(ref))
}
