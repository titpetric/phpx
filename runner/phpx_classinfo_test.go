//go:build phpx

package runner

import (
	"io"
	"slices"
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestPhpxClassAliasOfInterface(t *testing.T) {
	rt := mustNew(t, io.Discard, Options{})
	if rt.PhpxClassAlias("No\\Such\\Thing", "Alias", false) {
		t.Fatal("an unknown original was aliased")
	}
}

func TestPhpxAliasMatches(t *testing.T) {
	phpxInterfaceAliases.Store("legacy_x", "x")
	if !phpxAliasMatches("Legacy_X", "X") || !phpxAliasMatches("x", "legacy_x") {
		t.Fatal("an alias and its interface are one")
	}
	if phpxAliasMatches("Y", "X") {
		t.Fatal("two interfaces were taken for one")
	}
}

func TestPhpxClassAliasAppendsDeclaredOrder(t *testing.T) {
	rt := mustNew(t, io.Discard, Options{})
	rt.RegisterClass(&model.Class{Name: "Base"})
	rt.RegisterClass(&model.Class{Name: "Other"})
	base := len(rt.DeclaredClasses())
	if !rt.PhpxClassAlias("Base", "ZAlias", false) {
		t.Fatal("class_alias of Base refused")
	}
	first := rt.DeclaredClasses()
	if got := first[base:]; !slices.Equal(got, []string{"zalias"}) {
		t.Errorf("after first alias declared classes tail = %v, want [zalias]", got)
	}
	if !rt.PhpxClassAlias("Other", "AAlias", false) {
		t.Fatal("class_alias of Other refused")
	}
	second := rt.DeclaredClasses()
	if got := second[len(first):]; !slices.Equal(got, []string{"aalias"}) {
		t.Errorf("after second alias declared classes tail = %v, want [aalias]", got)
	}
}
