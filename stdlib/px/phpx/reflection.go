//go:build phpx

package phpx

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/modelutil"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Reflection`, registerPhpxReflection)
}

// registerPhpxReflection installs the primitives the Reflection prelude is
// written over: what a class declares, an instance without its constructor,
// and a property read or write whatever its visibility.
func registerPhpxReflection(rt *runner.Runtime) {
	rt.RegisterFunc("__phpx_class_info", func(v any) any { return rt.PhpxReflectClass(v, true) })
	rt.RegisterFunc("__phpx_new_noctor", func(class string) (any, error) { return rt.PhpxNewWithoutConstructor(class) })
	// __phpx_call runs a script callable the prelude invokes, such as a lazy
	// object's initializer, through the runtime's own call path. The compiled
	// engine matches the call by the type it compiled the argument with, so a
	// closure the prelude calls directly can reach the body with the wrong
	// value after the runtime served another program.
	rt.RegisterFunc("__phpx_call", func(callable any, args ...any) (any, error) {
		fn, ok := rt.Callable(callable)
		if !ok {
			return nil, fmt.Errorf("value is not callable")
		}
		return fn(args...)
	})
	// __phpx_reflect_invoke runs ReflectionMethod::invokeArgs, which reaches a
	// member whatever its visibility; call_user_func_array does not.
	rt.RegisterFunc("__phpx_reflect_invoke", func(target any, method string, args *model.Array) (any, error) {
		list := make([]any, 0, args.Len())
		args.Range(func(_, v any) bool { list = append(list, v); return true })
		return rt.PhpxReflectInvoke(target, method, list)
	})
	rt.RegisterFunc("__phpx_param_default", func(class, method string, i int64) (any, error) {
		return rt.PhpxParamDefault(class, method, int(i))
	})
	rt.RegisterFunc("__phpx_prop_get", func(obj any, name string) (any, error) {
		o, ok := obj.(*model.Object)
		if !ok {
			return nil, fmt.Errorf("ReflectionProperty::getValue(): Argument #1 ($object) must be provided for instance properties")
		}
		// getValue() answers the property by value, as php reads a property: a
		// write to an array it returns leaves the object's own array alone.
		return modelutil.CopyArrayValue(runner.PhpxGetProp(o, name)), nil
	})
	rt.RegisterFunc("__phpx_prop_set", func(obj any, name string, v any) error {
		o, ok := obj.(*model.Object)
		if !ok {
			return fmt.Errorf("ReflectionProperty::setValue(): Argument #1 ($objectOrValue) must be of type object")
		}
		runner.PhpxSetProp(o, name, v)
		return nil
	})
	rt.RegisterFunc("__phpx_prop_isset", func(obj any, name string) bool {
		o, ok := obj.(*model.Object)
		if !ok {
			return false
		}
		_, has := o.Props[name]
		return has
	})
	rt.RegisterFunc("__phpx_static_prop", func(class, name string, rest ...any) (any, error) {
		v, err := rt.PhpxStaticProp(strings.TrimPrefix(class, "\\"), name, rest...)
		if len(rest) != 2 {
			v = modelutil.CopyArrayValue(v)
		}
		return v, err
	})
	// constant("Class::NAME") reads a class constant, inherited ones included.
	if upstream, ok := rt.LookupFunc("constant"); ok {
		if prev, ok := upstream.(func(string) (any, error)); ok {
			rt.RegisterFunc("constant", func(name string) (any, error) {
				if class, konst, found := strings.Cut(name, "::"); found {
					return rt.PhpxClassConst(class, konst)
				}
				return prev(name)
			})
		}
	}
	// defined("Class::NAME") asks the same table, an enum case among them.
	if upstream, ok := rt.LookupFunc("defined"); ok {
		if prev, ok := upstream.(func(string) bool); ok {
			rt.RegisterFunc("defined", func(name string) bool {
				if class, konst, found := strings.Cut(name, "::"); found {
					_, err := rt.PhpxClassConst(class, konst)
					return err == nil
				}
				return prev(name)
			})
		}
	}
	// __phpx_classref names the class a value stands for: an object's class, or
	// the string itself. It is what `$cls::NAME` reads its class from.
	rt.RegisterFunc("__phpx_classref", func(v any) (string, error) {
		switch t := v.(type) {
		case string:
			return strings.TrimPrefix(t, "\\"), nil
		case *model.Object:
			if t.Class != nil {
				return t.Class.Name, nil
			}
		}
		return "", fmt.Errorf("Cannot use a value of type %T as a class name", v)
	})
	// __phpx_attributes(file, key) lists the attributes written above a class,
	// method or property, and __phpx_doc(file, key) its doc comment.
	rt.RegisterFunc("__phpx_attributes", func(file, key string) any {
		attrs, _ := rt.PhpxAttributes(file, key)
		return attrs
	})
	rt.RegisterFunc("__phpx_doc", func(file, key string) any {
		_, doc := rt.PhpxAttributes(file, key)
		return doc
	})
	rt.RegisterFunc("__phpx_param_attributes", func(file, key string, position int64) any {
		return rt.PhpxParamAttributes(file, key, int(position))
	})
	rt.RegisterFunc("__phpx_attribute_args", func(file, class, args string) (any, error) {
		return rt.PhpxAttributeArguments(file, class, args)
	})
	rt.RegisterFunc("__phpx_prop_default", func(class, name string) (any, error) {
		return rt.PhpxPropDefault(class, name)
	})
	rt.RegisterFunc("__phpx_func_info", func(f any) any { return rt.PhpxFuncInfo(f) })
	rt.RegisterFunc("__phpx_closure_uses", func(f any) any { return rt.PhpxClosureUses(f) })
}
