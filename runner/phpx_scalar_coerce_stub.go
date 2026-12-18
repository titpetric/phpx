//go:build !phpx

package runner

import "reflect"

// phpxCoerceScalar answers the untagged build, which converts no argument
// php's weak mode would: the fork's coercion arrives with its own area.
func phpxCoerceScalar(reflect.Type, any) (reflect.Value, bool) {
	return reflect.Value{}, false
}
