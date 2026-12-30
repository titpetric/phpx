//go:build phpx

package runner

import (
	"strings"
	"sync"

	"github.com/titpetric/phpx/model"
)

// PhpxClassParents answers php's class_parents(): the chain `extends` names,
// nearest first, keyed by class name. A class no declaration answers is false.
func (rt *Runtime) PhpxClassParents(class any, autoload bool) any {
	var chain []string
	switch v := class.(type) {
	case *model.Object:
		if v.Class == nil {
			return false
		}
		chain = v.Class.Ancestors
	case string:
		name := strings.TrimPrefix(v, "\\")
		if ok, _ := rt.ClassExists(name, autoload); !ok {
			return false
		}
		c, found := rt.lookupClass(name)
		if !found {
			return false
		}
		chain = c.Ancestors
	default:
		return false
	}
	out := model.NewArray()
	for _, name := range chain {
		out.Set(name, name)
	}
	return out
}

// phpxImplementsAs keeps the `implements` names of a class as the declaration
// spelled them. model.Class holds them lower-cased, which is enough to answer
// instanceof and not enough for class_implements() to name them.
var phpxImplementsAs sync.Map // *model.Class -> []string

// phpxRecordImplements notes the names cd listed, as written.
func phpxRecordImplements(c *model.Class, cd *model.ClassDecl) {
	if len(cd.Implements) > 0 {
		phpxImplementsAs.Store(c, cd.Implements)
	}
}

// PhpxClassImplements answers php's class_implements(): every interface the
// class lists, its parents' and the ones they extend, keyed by name. A class no
// declaration answers is false.
func (rt *Runtime) PhpxClassImplements(class any, autoload bool) any {
	var names []string
	switch v := class.(type) {
	case *model.Object:
		if v.Class == nil {
			return false
		}
		names = rt.phpxClassInterfaces(v.Class)
	case string:
		name := strings.TrimPrefix(v, "\\")
		if phpxHostImplements(name, "DateTimeInterface") {
			names = []string{"DateTimeInterface"}
			break
		}
		if ok, _ := rt.ClassExists(name, autoload); ok {
			c, found := rt.lookupClass(name)
			if !found {
				return false
			}
			names = rt.phpxClassInterfaces(c)
			break
		}
		if ok, _ := rt.InterfaceExists(name, autoload); !ok {
			return false
		}
		names = rt.phpxInterfaceChain(name, nil)
	default:
		// A value a binding made: the date classes implement DateTimeInterface.
		host := instanceOfClass(class)
		if host == "" || !phpxHostImplements(host, "DateTimeInterface") {
			return false
		}
		names = []string{"DateTimeInterface"}
	}
	out := model.NewArray()
	for _, name := range names {
		name = rt.phpxInterfaceName(name)
		out.Set(name, name)
	}
	return out
}

// phpxClassInterfaces lists the interfaces of c and its ancestors with the
// interfaces those extend, nearest first.
func (rt *Runtime) phpxClassInterfaces(c *model.Class) []string {
	var out []string
	seen := map[string]bool{}
	add := func(name string) {
		if !seen[strings.ToLower(name)] {
			seen[strings.ToLower(name)] = true
			out = append(out, name)
		}
	}
	walk := func(cl *model.Class) {
		listed, ok := phpxImplementsAs.Load(cl)
		if !ok {
			for _, n := range cl.Implements {
				add(n)
			}
			return
		}
		for _, n := range listed.([]string) {
			n = strings.TrimPrefix(n, "\\")
			add(n)
			rt.InterfaceExists(n, true)
			for _, up := range rt.phpxInterfaceChain(n, nil) {
				add(up)
			}
		}
	}
	walk(c)
	for _, anc := range c.Ancestors {
		if parent, ok := rt.lookupClass(anc); ok {
			walk(parent)
		}
	}
	return out
}

// phpxBuiltinInterfaces spells the interfaces the engine knows without a
// declaration. The class table keeps `implements` names lower-cased.
var phpxBuiltinInterfaces = map[string]string{
	"countable": "Countable", "arrayaccess": "ArrayAccess", "iterator": "Iterator",
	"iteratoraggregate": "IteratorAggregate", "traversable": "Traversable",
	"stringable": "Stringable", "jsonserializable": "JsonSerializable",
	"throwable": "Throwable", "unitenum": "UnitEnum", "backedenum": "BackedEnum",
	"serializable": "Serializable",
}

// phpxInterfaceName restores the spelling an interface was declared with.
func (rt *Runtime) phpxInterfaceName(name string) string {
	if id, ok := rt.lookupInterface(name); ok {
		return id.Name
	}
	if spelled, ok := phpxBuiltinInterfaces[strings.ToLower(name)]; ok {
		return spelled
	}
	return name
}

// phpxInterfaceChain lists the interfaces an interface extends, transitively.
func (rt *Runtime) phpxInterfaceChain(name string, seen map[string]bool) []string {
	id, ok := rt.lookupInterface(name)
	if !ok {
		return nil
	}
	if seen == nil {
		seen = map[string]bool{}
	}
	var out []string
	for _, parent := range id.Extends {
		parent = strings.TrimPrefix(parent, "\\")
		if seen[parent] {
			continue
		}
		seen[parent] = true
		// The extended interface may live in another file; load it before
		// asking what it extends, as php does at class composition.
		if _, known := rt.lookupInterface(parent); !known {
			// Built-in interfaces are known without a file; no autoloader is
			// asked for Traversable or Stringable.
			if _, builtin := phpxBuiltinInterfaces[strings.ToLower(parent)]; !builtin {
				rt.InterfaceExists(parent, true)
			}
		}
		out = append(out, parent)
		out = append(out, rt.phpxInterfaceChain(parent, seen)...)
	}
	return out
}

// PhpxEnumExists answers enum_exists(): the name is declared and is an enum.
// The parser writes an enum as a final class implementing UnitEnum and, when
// backed, BackedEnum, so those interfaces are what this reads.
func (rt *Runtime) PhpxEnumExists(name string, autoload bool) bool {
	name = strings.TrimPrefix(name, "\\")
	if !rt.hasClass(name) {
		if !autoload || rt.autoload(name, nil) != nil {
			return false
		}
	}
	class, ok := rt.lookupClass(name)
	if !ok {
		return false
	}
	for _, iface := range rt.phpxClassInterfaces(class) {
		switch strings.ToLower(strings.TrimPrefix(iface, "\\")) {
		case "unitenum", "backedenum":
			return true
		}
	}
	return false
}

// PhpxClassAlias makes alias another name for the declared class original, which
// is php's class_alias(). It reports false when original is not declared or
// alias is taken.
func (rt *Runtime) PhpxClassAlias(original, alias string, autoload bool) bool {
	original, alias = strings.TrimPrefix(original, "\\"), strings.TrimPrefix(alias, "\\")
	if ok, _ := rt.ClassExists(original, autoload); !ok {
		// An interface is aliased by its declaration.
		if ok, _ := rt.InterfaceExists(original, autoload); ok {
			if id, found := rt.phpxLookupInterface(original); found {
				if _, taken := rt.interfaces[alias]; taken {
					return false
				}
				if _, taken := rt.interfacesFold[foldName(alias)]; taken {
					return false
				}
				rt.interfaces[alias] = id
				rt.interfacesFold[foldName(alias)] = id
				phpxInterfaceAliases.Store(strings.ToLower(alias), strings.ToLower(id.Name))
				return true
			}
		}
		return false
	}
	c, found := rt.lookupClass(original)
	if !found {
		return false
	}
	// php records a class alias under its lowercase spelling in
	// get_declared_classes while keeping lookup case-insensitive.
	key := strings.ToLower(alias)
	if _, taken := rt.classes[key]; taken {
		return false
	}
	if _, taken := rt.classesFold[foldName(alias)]; taken {
		return false
	}
	rt.classes[key] = c
	rt.classesFold[foldName(alias)] = c
	// php declares the alias name at the call, so get_declared_classes appends
	// it to the list a caller reads the tail of, as PHPUnit's discovery does.
	rt.declOrder = append(rt.declOrder, key)
	return true
}

// phpxWidenImplements adds the interfaces the listed ones extend to what the
// class answers instanceof, loading an interface from a file nothing has
// included yet: `implements NotFoundExceptionInterface` is also
// ContainerExceptionInterface and Throwable.
func (rt *Runtime) phpxWidenImplements(c *model.Class, cd *model.ClassDecl) {
	for _, name := range cd.Implements {
		name = strings.TrimPrefix(name, "\\")
		if _, known := rt.lookupInterface(name); !known {
			// An interface the engine carries without a declaration is no
			// reason to ask the script's autoloaders for it.
			if _, builtin := phpxBuiltinInterfaces[strings.ToLower(name)]; builtin {
				continue
			}
			if ok, _ := rt.InterfaceExists(name, true); !ok {
				continue
			}
		}
		if id, ok := rt.phpxLookupInterface(name); ok && !strings.EqualFold(id.Name, name) {
			// The class listed an alias of the interface; it answers to the
			// declared name too.
			c.Implements = phpxMergeNames(c.Implements, strings.ToLower(id.Name))
		}
		for _, up := range rt.phpxInterfaceChain(name, nil) {
			c.Implements = phpxMergeNames(c.Implements, strings.ToLower(up))
		}
	}
}

// phpxInterfaceAliases maps a lower-cased interface alias to the lower-cased
// declared name, for instanceof against either spelling.
var phpxInterfaceAliases sync.Map

// phpxAliasMatches reports whether the interface listed as have and the one
// asked for as want are one interface under two names.
func phpxAliasMatches(have, want string) bool {
	canon := func(n string) string {
		n = strings.ToLower(strings.TrimPrefix(n, "\\"))
		if real, ok := phpxInterfaceAliases.Load(n); ok {
			return real.(string)
		}
		return n
	}
	return canon(have) == canon(want)
}
