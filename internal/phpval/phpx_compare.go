package phpval

import (
	"github.com/titpetric/phpx/model"
)

// hostComparer is a Go value that orders itself against another value of its kind.
type hostComparer interface {
	PhpxCompare(other any) (int, bool)
}

// hostCompare asks either side of a comparison to order the pair.
func hostCompare(x, y any) (int, bool) {
	if r, ok := hostCompareSide(x, y); ok {
		return r, true
	}
	if r, ok := hostCompareSide(y, x); ok {
		return -r, true
	}
	return 0, false
}

// hostCompareSide resolves both sides' host values and asks x to order the pair.
func hostCompareSide(x, y any) (int, bool) {
	if c, ok := hostValue(x).(hostComparer); ok {
		return c.PhpxCompare(hostValue(y))
	}
	return 0, false
}

// hostValue answers the Go value behind a script object that extends a host
// class, and v itself for every other value.
func hostValue(v any) any {
	obj, ok := v.(*model.Object)
	if !ok || PhpxObjectHost == nil {
		return v
	}
	if host, found := PhpxObjectHost(obj); found {
		return host
	}
	return v
}
