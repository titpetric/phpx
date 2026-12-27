package model

import (
	"sync/atomic"
)

// Cell holds a value that two names share, which is what a php reference is: a
// variable, a property or a by-reference parameter that was bound to it reads
// and writes the one slot. An array element is not given one here.
type Cell struct {
	V any
	// version counts the writes through Set, read by the destructor's
	// reachability cache the same way Array.Version is.
	version uint32
	// Mirror, when set, receives each value written through Set: a cell made
	// around a `static` variable keeps the variable's persistent slot current.
	Mirror func(any)
	// named counts the named bindings that still alias the cell: scope
	// variables, object properties, static bags and captured closure variables.
	// A cell no longer aliased by a name is an orphan: when one array slot
	// holds it, php collapses the reference to a value, so a copy of the
	// array no longer writes through it.
	named int
	// slots records the array elements that hold the cell as a reference.
	slots []cellSlot
}

// cellSlot names one array element holding a cell.
type cellSlot struct {
	arr *Array
	key any
}

// RetainNamed records that another named binding aliases the cell.
func (c *Cell) RetainNamed() { c.named++ }

// ReleaseNamed drops a named alias and collapses the cell when it was the last
// name and one array slot holds it, as php's reference count does.
func (c *Cell) ReleaseNamed() {
	if c.named > 0 {
		c.named--
	}
	c.collapseOrphan()
}

// AddSlot records that arr key holds the cell as a reference. A split or
// re-registration of the same array handle and key is one slot, not two.
func (c *Cell) AddSlot(arr *Array, key any) {
	for _, slot := range c.slots {
		if slot.arr == arr && slot.key == key {
			return
		}
	}
	c.slots = append(c.slots, cellSlot{arr: arr, key: key})
}

// RemoveSlot drops the record of arr key holding the cell.
func (c *Cell) RemoveSlot(arr *Array, key any) {
	for i := len(c.slots) - 1; i >= 0; i-- {
		if c.slots[i].arr == arr && c.slots[i].key == key {
			c.slots = append(c.slots[:i], c.slots[i+1:]...)
			return
		}
	}
}

// collapseOrphan replaces the sole array element holding a cell no name aliases
// with the cell's value. An array-to-array reference still counts two slots and
// stays a reference, as php keeps it.
func (c *Cell) collapseOrphan() {
	if c.named != 0 || len(c.slots) != 1 {
		return
	}
	slot := c.slots[0]
	c.slots = nil
	slot.arr.collapseCell(slot.key, c)
}

// Set writes the value the cell holds.
func (c *Cell) Set(v any) {
	c.version++
	c.V = v
	if c.Mirror != nil {
		c.Mirror(v)
	}
}

// Version counts the writes made to the cell.
func (c *Cell) Version() uint32 { return c.version }

// CellValue answers the value a cell holds, and any other value as it is.
func CellValue(v any) any {
	if c, ok := v.(*Cell); ok {
		return c.V
	}
	return v
}

// PhpxAnyByRef is set once a function, method or closure that takes a parameter
// by reference has been parsed. Until then a call passes values alone and pays
// nothing for references.
var PhpxAnyByRef atomic.Bool

// RefArg is an argument a call site could pass by reference: the value, and a
// way to make the cell behind the lvalue that wrote it. The callee that takes
// the parameter by reference makes the cell; any other callee reads the value.
type RefArg struct {
	Value any
	Make  func() *Cell
}

// Setter answers the callback a Go binding takes for an output parameter: it
// writes into the cell behind the lvalue, so the caller's variable sees it.
func (r *RefArg) Setter() func(any) {
	var cell *Cell
	return func(v any) {
		if cell == nil && r.Make != nil {
			cell = r.Make()
		}
		if cell != nil {
			cell.V = v
		}
	}
}
