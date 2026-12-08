package engine

import "github.com/titpetric/phpx/model"

// coerceHost is the optional host capability behind a typed parameter: it
// answers the value php's weak mode binds, or the TypeError php raises.
type coerceHost interface {
	CoerceArg(decl *model.FuncDecl, class string, index int, v any) (any, error)
}

// coerceArg binds one positional argument through the host's typed-parameter
// rule. A definition without a declaration, an index past the declared
// parameters, and a host without the capability pass the value through.
func (st *execState) coerceArg(def userFuncDef, class string, index int, v any) (any, error) {
	if def.decl == nil || index < 0 || index >= len(def.decl.Params) {
		return v, nil
	}
	host, ok := st.host.(coerceHost)
	if !ok {
		return v, nil
	}
	return host.CoerceArg(def.decl, class, index, v)
}
