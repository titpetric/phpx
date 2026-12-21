package model

import (
	"sort"
)

// Object is a class instance: a property bag plus a pointer back to its class.
// Because the Class holds the methods (resolved by the runtime), an Object
// passed into expr-lang exposes its Props for `$obj->field` style access.
//
// Props is a Go map without inherent order. The order slice records the
// sequence the properties arrive in. A reader passes through Names or Range;
// none ranges the map, because PHP reads properties back in a defined order. A
// script can see that order: json_encode, print_r, var_dump,
// get_object_vars, the `(array)` cast and `foreach` all read them back in it.
type Object struct {
	Class *Class
	Props map[string]any
	ID    string
	order []string
	// refs records that a property holds a value that can reach a tracked
	// instance. The destructor's walk reads it to skip the properties of an
	// object holding plain scalars.
	refs bool
	// version counts the writes to the property table. The destructor's
	// reachability cache reads it to tell a walked subtree from a changed one.
	version uint32
	// PhpxHost is the Go value behind an object whose class extends a host
	// class, such as DateTime or PDO. The fork keeps it beside the object so
	// it is freed with the object; a global table kept every instance alive.
	PhpxHost any
}

// Version counts the writes made to the property table through this object.
func (o *Object) Version() uint32 { return o.version }

// HoldsRefs reports whether a property can reach a tracked instance.
func (o *Object) HoldsRefs() bool { return o != nil && o.refs }

// NewObject builds an instance with field defaults applied.
func NewObject(c *Class) *Object {
	size := 0
	if c != nil {
		size = len(c.Fields)
	}
	return &Object{Class: c, Props: make(map[string]any, size), order: make([]string, 0, size)}
}

// SetID records the PHP variable receiving this constructed object.
func (o *Object) SetID(id string) {
	o.ID = id
}

// SetProp writes a property, recording the name on its first write.
// Assigning to a property already set leaves its position alone, as PHP does.
func (o *Object) SetProp(name string, v any) {
	o.version++
	if o.Props == nil {
		o.Props = map[string]any{}
	}
	cur, exists := o.Props[name]
	if !exists {
		o.order = append(o.order, name)
	}
	if cell, ok := cur.(*Cell); ok {
		if bound, isBound := v.(*Cell); isBound {
			if bound != cell {
				cell.ReleaseNamed()
				bound.RetainNamed()
				o.Props[name] = bound
			}
			return
		}
		cell.Set(v)
		return
	}
	if bound, isBound := v.(*Cell); isBound {
		bound.RetainNamed()
	}
	if !o.refs && refValue(v) {
		o.refs = true
	}
	o.Props[name] = v
}

// BindProp makes the property the slot of cell, which is what `$o->p = &$x`
// does: a later write through either name is a write to both.
func (o *Object) BindProp(name string, cell *Cell) {
	o.version++
	if o.Props == nil {
		o.Props = map[string]any{}
	}
	if _, exists := o.Props[name]; !exists {
		o.order = append(o.order, name)
	}
	if cur, ok := o.Props[name].(*Cell); ok && cur != cell {
		cur.ReleaseNamed()
	}
	o.refs = true
	o.Props[name] = cell
	cell.RetainNamed()
}

// PropCell answers the cell behind a property, making one around the current
// value the first time a reference to the property is taken.
func (o *Object) PropCell(name string) *Cell {
	if o.Props == nil {
		o.Props = map[string]any{}
	}
	if cell, ok := o.Props[name].(*Cell); ok {
		return cell
	}
	cell := &Cell{V: o.Props[name]}
	if _, exists := o.Props[name]; !exists {
		o.order = append(o.order, name)
	}
	o.version++
	o.refs = true
	o.Props[name] = cell
	cell.RetainNamed()
	return cell
}

// Prop reads a property.
func (o *Object) Prop(name string) (any, bool) {
	v, ok := o.Props[name]
	return CellValue(v), ok
}

// DeleteProp removes a property. A later write to a declared field returns it
// to its declared position, because Names reads the declarations first; SetProp
// appends a dynamic one, which lands at the end. Both are PHP's behaviour.
func (o *Object) DeleteProp(name string) {
	if _, ok := o.Props[name]; !ok {
		return
	}
	o.version++
	if cell, ok := o.Props[name].(*Cell); ok {
		cell.ReleaseNamed()
	}
	delete(o.Props, name)
	for i, have := range o.order {
		if have == name {
			o.order = append(o.order[:i], o.order[i+1:]...)
			break
		}
	}
}

// Len counts the properties the object holds.
func (o *Object) Len() int {
	return len(o.Props)
}

// Names returns the property names in the order PHP reads them back: the
// declared fields first, in declaration order, then the properties the script
// added, in the order it added them.
//
// Any property written straight into Props, bypassing SetProp, is still reported.
// It sorts after the recorded properties. It does not disappear. A missed call
// site degrades to the order this type had before it recorded one.
func (o *Object) Names() []string {
	out := make([]string, 0, len(o.Props))
	if o.Class != nil {
		for _, field := range o.Class.Fields {
			if _, ok := o.Props[field.Name]; ok {
				out = append(out, field.Name)
			}
		}
	}
	for _, name := range o.order {
		if _, ok := o.Props[name]; !ok {
			continue
		}
		if o.Class != nil && o.Class.declares(name) {
			continue
		}
		out = append(out, name)
	}
	if len(out) < len(o.Props) {
		out = o.appendUnrecorded(out)
	}
	return out
}

// appendUnrecorded adds the properties Names missed, sorted for a stable Props list.
func (o *Object) appendUnrecorded(out []string) []string {
	have := make(map[string]bool, len(out))
	for _, name := range out {
		have[name] = true
	}
	rest := make([]string, 0, len(o.Props)-len(out))
	for name := range o.Props {
		if !have[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// Range calls fn per property in Names order, stopping on false.
func (o *Object) Range(fn func(name string, v any) bool) {
	for _, name := range o.Names() {
		if !fn(name, CellValue(o.Props[name])) {
			return
		}
	}
}
