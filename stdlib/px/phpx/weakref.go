//go:build phpx

package phpx

import (
	"weak"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\WeakReference`, registerPhpxWeakReference)
}

// registerPhpxWeakReference installs WeakReference, which holds an instance
// without keeping it alive: a parser stores a weak reference to itself in a
// static table so the table does not close a cycle.
func registerPhpxWeakReference(rt *runner.Runtime) {
	rt.RegisterConstructor("WeakReference", func() *WeakReference { return &WeakReference{} })
	rt.RegisterFunc("WeakReference::create", func(obj *model.Object) *WeakReference {
		if obj == nil {
			return &WeakReference{}
		}
		return &WeakReference{obj: weak.Make(obj)}
	})
}

// WeakReference is the object WeakReference::create answers.
type WeakReference struct {
	obj weak.Pointer[model.Object]
}

// Get answers the instance while anything else still holds it, or nil.
func (w *WeakReference) Get() any {
	if w == nil || w.obj == (weak.Pointer[model.Object]{}) {
		return nil
	}
	if obj := w.obj.Value(); obj != nil {
		return obj
	}
	return nil
}
