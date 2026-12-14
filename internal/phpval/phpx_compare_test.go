package phpval

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

type tick int

func (t tick) PhpxCompare(o any) (int, bool) {
	u, ok := o.(tick)
	if !ok {
		return 0, false
	}
	return int(t) - int(u), true
}

type identityToken struct{ id int }

func (*identityToken) PhpIdentityCompared() {}

func TestIdentityCompared(t *testing.T) {
	one := &identityToken{id: 1}
	two := &identityToken{id: 2}
	if Compare(one, two) == 0 || Compare(two, one) == 0 {
		t.Fatal("two distinct identity values are never equal")
	}
	if Compare(one, one) != 0 {
		t.Fatal("an identity value equals itself")
	}
	if !Identical(one, one) || Identical(one, two) {
		t.Fatal("=== holds only for the same identity value")
	}
	if Compare(one, 1) == 0 {
		t.Fatal("an identity value is not equal to a scalar")
	}
}

func TestHostCompare(t *testing.T) {
	if Compare(tick(1), tick(2)) >= 0 || Compare(tick(2), tick(1)) <= 0 || Compare(tick(3), tick(3)) != 0 {
		t.Fatal("a host value orders itself")
	}
}

func TestHostCompareObjectHost(t *testing.T) {
	old := PhpxObjectHost
	defer func() { PhpxObjectHost = old }()
	PhpxObjectHost = func(v any) (any, bool) {
		obj := v.(*model.Object)
		d, ok := obj.Props["at"]
		return d, ok
	}
	one := &model.Object{Props: map[string]any{"at": tick(1)}}
	two := &model.Object{Props: map[string]any{"at": tick(2)}}
	if Compare(one, two) >= 0 || Compare(two, one) <= 0 || Compare(one, one) != 0 {
		t.Fatal("an object that extends a host class orders by its host value")
	}
}
