package runner

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestPhpxReadLValue pins the value an increment or compound assignment reads.
func TestPhpxReadLValue(t *testing.T) {
	t.Parallel()
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	scope := rt.newScope()
	scope.Set("x", int64(3))
	got, err := rt.readLValue(&model.Var{Name: "x"}, scope)
	if err != nil || got != int64(3) {
		t.Fatalf("readLValue = %v, %v", got, err)
	}
}
