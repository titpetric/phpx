//go:build phpx

package runner

import (
	"github.com/titpetric/phpx/model"
)

// phpxPrivateMethod answers the private method the running body's own class
// declares under name. php resolves `$this->f()` in the scope of the class
// that wrote it: a private method is not inherited, so a child's public method
// of the same name is not the one the parent's body calls.
func (rt *Runtime) phpxPrivateMethod(scope *Scope, receiver *model.Class, name string) (*model.Class, *model.FuncDecl, bool) {
	from := phpxCallerClass(scope)
	if from == "" || receiver == nil {
		return nil, nil, false
	}
	// php's private scope reaches an object of the running class, not any
	// object: `$facade->f()` from inside a class that declares a private f
	// dispatches on the facade.
	if receiver.Name != from {
		found := false
		for _, ancestor := range receiver.Ancestors {
			if ancestor == from {
				found = true
				break
			}
		}
		if !found {
			return nil, nil, false
		}
	}
	class, ok := rt.lookupClass(from)
	if !ok {
		return nil, nil, false
	}
	decl, ok := lookupPHPMethod(class, name)
	if !ok || decl.Visibility != "private" || rt.phpxOwnerClass(class, decl) != from {
		return nil, nil, false
	}
	return class, decl, true
}
