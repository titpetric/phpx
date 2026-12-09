//go:build phpx

package runner

// PhpxLooseEqual answers php's == for a binding that compares script values,
// such as array_keys() filtering by a value.
func PhpxLooseEqual(a, b any) bool { return phpLooseEqual(a, b) }
