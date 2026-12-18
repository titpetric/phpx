//go:build !phpx

package runner

import (
	"reflect"
)

// phpxCoerceScalar answers the untagged build, which converts no numeric string.
func phpxCoerceScalar(reflect.Type, any) (reflect.Value, bool) {
	return reflect.Value{}, false
}
