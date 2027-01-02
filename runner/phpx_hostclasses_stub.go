//go:build !phpx

package runner

// phpxHiddenHostClass keeps the upstream build unchanged: its constructors
// are not hidden from class_exists.
func (rt *Runtime) phpxHiddenHostClass(string) bool { return false }
