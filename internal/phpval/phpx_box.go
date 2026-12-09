package phpval

// smallIntCount bounds the cache: PHP's zval holds an integer inline and a Go interface does not.
const smallIntCount = 1024

var smallInts [smallIntCount]any

func init() {
	for i := range smallInts {
		smallInts[i] = int64(i)
	}
}

// BoxInt returns v as an interface, reusing the box of a small value.
func BoxInt(v int64) any {
	if uint64(v) < smallIntCount {
		return smallInts[v]
	}
	return v
}
