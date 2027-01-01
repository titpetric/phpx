package flags

import (
	"fmt"
)

// phpxInlineCode consumes php's -r <code> at index i and records it on o.
func phpxInlineCode(o *Options, args []string, i int) (int, bool, error) {
	if args[i] != "-r" {
		return i, false, nil
	}
	if i+1 == len(args) {
		return i, true, fmt.Errorf("-r requires an argument")
	}
	o.Code = args[i+1]
	o.CodeSet = true
	return i + 1, true, nil
}
