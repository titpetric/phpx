//go:build phpx

package runner

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpx/model"
)

// phpxStaticKey is the MethodOwner key a static property's owner sits under.
// A method name cannot start with a dollar sign, so no method collides.
func phpxStaticKey(name string) string {
	return "$" + name
}

// phpxShareStatics records, for each static a class inherits without
// redeclaring, the class that holds its storage. Called before the merge, so
// c.Statics still lists the class's own and trait-supplied declarations.
func phpxShareStatics(c *model.Class, parent *model.Class) {
	for _, field := range parent.Statics {
		if phpxHasField(c.Statics, field.Name) {
			continue
		}
		owner := parent.MethodOwner[phpxStaticKey(field.Name)]
		if owner == "" {
			owner = parent.Name
		}
		c.MethodOwner[phpxStaticKey(field.Name)] = owner
	}
}

// staticStorageFor resolves `Class::$name` to the bag holding that property.
// A property the class inherited lives in the bag of the class that declared
// it, which is php's shared storage; a redeclaration keeps its own.
func (rt *Runtime) staticStorageFor(class, name string, scope *Scope) (map[string]any, error) {
	// `static::$x` names the called class, which may redeclare the property;
	// the owner lookup below sends an inherited one to the class that holds it.
	resolved, err := resolveCalledClass(class, scope)
	if err != nil {
		return nil, err
	}
	bag, err := rt.staticStorage(resolved, scope)
	if err != nil {
		return nil, err
	}
	decl, ok := rt.lookupClass(resolved)
	if !ok {
		return bag, nil
	}
	owner := decl.MethodOwner[phpxStaticKey(name)]
	if owner != "" && !strings.EqualFold(owner, decl.Name) {
		if bag, err = rt.staticStorage(owner, scope); err != nil {
			return nil, err
		}
	}
	// php refuses a name the class does not declare. A declared property is
	// seeded in its bag at the first access, a null default included, so a
	// missing key is a name no declaration in the chain carries.
	if _, ok := bag[name]; !ok {
		return nil, &phpxStaticUndeclared{msg: fmt.Sprintf("Access to undeclared static property %s::$%s", decl.Name, name)}
	}
	return bag, nil
}

// phpxStaticUndeclared is php's error for a static name no declaration
// carries. Quiet marks it for isset() and empty(), which answer false and
// true without one, the way a hidden property does.
type phpxStaticUndeclared struct{ msg string }

func (e *phpxStaticUndeclared) Error() string          { return e.msg }
func (e *phpxStaticUndeclared) ThrowableClass() string { return "Error" }
func (e *phpxStaticUndeclared) Quiet() bool            { return true }

// phpxStaticDeclared reports whether an undeclared static access is refused.
// The fork build refuses it, as php does; an untagged build keeps upstream's
// lenient read that answers null.
func phpxStaticDeclared() bool { return true }

// phpxStaticName resolves the property name of a static access, the value
// `Class::${expr}` names supplying one.
func (rt *Runtime) phpxStaticName(tgt *model.StaticProp, scope *Scope) (string, error) {
	if tgt.NameExpr == nil {
		return tgt.Name, nil
	}
	v, err := rt.Eval(tgt.NameExpr, scope)
	if err != nil {
		return "", err
	}
	return phpString(v), nil
}

// phpxHasField reports whether a field list declares the name.
func phpxHasField(fields []model.Field, name string) bool {
	for _, field := range fields {
		if strings.EqualFold(field.Name, name) {
			return true
		}
	}
	return false
}
