package engine

import (
	"errors"
	"testing"

	"github.com/titpetric/phpx/model"
)

type coerceStub struct {
	Host
	fn func(*model.FuncDecl, string, int, any) (any, error)
}

func (h coerceStub) CoerceArg(decl *model.FuncDecl, class string, index int, v any) (any, error) {
	return h.fn(decl, class, index, v)
}

func TestCoerceArgPassesWithoutADeclaration(t *testing.T) {
	t.Parallel()
	st := &execState{program: &Program{}, host: coerceStub{fn: func(*model.FuncDecl, string, int, any) (any, error) {
		t.Fatal("coerced a definition with no declaration")
		return nil, nil
	}}}
	if got, err := st.coerceArg(userFuncDef{}, "", 0, "x"); err != nil || got != "x" {
		t.Errorf("coerceArg = %v, %v, want x", got, err)
	}
}

func TestCoerceArgPassesPastTheDeclaredParameters(t *testing.T) {
	t.Parallel()
	decl := &model.FuncDecl{Params: []model.Param{{Name: "a", Type: "int"}}}
	st := &execState{program: &Program{}, host: coerceStub{fn: func(*model.FuncDecl, string, int, any) (any, error) {
		t.Fatal("coerced an argument no parameter names")
		return nil, nil
	}}}
	if got, err := st.coerceArg(userFuncDef{decl: decl}, "", 1, "x"); err != nil || got != "x" {
		t.Errorf("coerceArg = %v, %v, want x", got, err)
	}
}

func TestCoerceArgAsksTheHost(t *testing.T) {
	t.Parallel()
	decl := &model.FuncDecl{Params: []model.Param{{Name: "a", Type: "int"}}}
	st := &execState{program: &Program{}, host: coerceStub{fn: func(got *model.FuncDecl, class string, index int, v any) (any, error) {
		if got != decl || class != "C" || index != 0 || v != "42" {
			t.Errorf("host got %v, %q, %d, %v", got, class, index, v)
		}
		return int64(42), nil
	}}}
	if got, err := st.coerceArg(userFuncDef{decl: decl}, "C", 0, "42"); err != nil || got != int64(42) {
		t.Errorf("coerceArg = %v, %v, want 42", got, err)
	}
}

func TestCoerceArgAnswersTheHostError(t *testing.T) {
	t.Parallel()
	decl := &model.FuncDecl{Params: []model.Param{{Name: "a", Type: "int"}}}
	refused := errors.New("TypeError")
	st := &execState{program: &Program{}, host: coerceStub{fn: func(*model.FuncDecl, string, int, any) (any, error) {
		return nil, refused
	}}}
	if _, err := st.coerceArg(userFuncDef{decl: decl}, "", 0, "abc"); !errors.Is(err, refused) {
		t.Errorf("coerceArg error = %v, want %v", err, refused)
	}
}
