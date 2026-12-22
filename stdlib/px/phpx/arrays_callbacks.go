//go:build phpx

package phpx

import (
	"github.com/titpetric/phpx/modelutil"
	"sort"
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// registerArrayPredicates installs php 8.4's array_find family and the
// forward_static_call pair.
func registerArrayPredicates(rt *runner.Runtime) {
	scan := func(arr, cb any) (entry, bool, bool, error) {
		fn, ok := rt.Callable(cb)
		if !ok {
			return entry{}, false, false, &valueError{message: "Argument #2 ($callback) must be a valid callback"}
		}
		for _, e := range entriesOf(arr) {
			r, err := fn(e.val, e.key)
			if err != nil {
				return entry{}, false, false, err
			}
			if phpval.Truthy(r) {
				return e, true, true, nil
			}
		}
		return entry{}, false, true, nil
	}
	rt.RegisterFunc("array_find", func(arr, cb any) (any, error) {
		e, found, _, err := scan(arr, cb)
		if !found {
			return nil, err
		}
		return e.val, nil
	})
	rt.RegisterFunc("array_find_key", func(arr, cb any) (any, error) {
		e, found, _, err := scan(arr, cb)
		if !found {
			return nil, err
		}
		return e.key, nil
	})
	rt.RegisterFunc("array_any", func(arr, cb any) (bool, error) {
		_, found, _, err := scan(arr, cb)
		return found, err
	})
	rt.RegisterFunc("array_all", func(arr, cb any) (bool, error) {
		fn, ok := rt.Callable(cb)
		if !ok {
			return false, &valueError{message: "Argument #2 ($callback) must be a valid callback"}
		}
		for _, e := range entriesOf(arr) {
			r, err := fn(e.val, e.key)
			if err != nil || !phpval.Truthy(r) {
				return false, err
			}
		}
		return true, nil
	})
	rt.RegisterFunc("forward_static_call", func(cb any, args ...any) (any, error) {
		fn, ok := rt.Callable(cb)
		if !ok {
			return nil, &valueError{message: "forward_static_call(): Argument #1 ($callback) must be a valid callback"}
		}
		return fn(args...)
	})
	rt.RegisterFunc("forward_static_call_array", func(cb any, args any) (any, error) {
		fn, ok := rt.Callable(cb)
		if !ok {
			return nil, &valueError{message: "forward_static_call_array(): Argument #1 ($callback) must be a valid callback"}
		}
		var list []any
		for _, e := range entriesOf(args) {
			list = append(list, e.val)
		}
		return fn(list...)
	})
}

// registerArrayWalk installs array_walk and array_walk_recursive. The callback
// takes the value by reference: a script callback gets a reference argument,
// and the value it leaves there is written back to the element. The array is
// walked live, as php walks it: an element appended during the callback is
// visited, and one removed before the walk reaches it is skipped.
func registerArrayWalk(rt *runner.Runtime) {
	var walk func(arr any, cb any, extra []any, recursive bool) error
	walk = func(arr any, cb any, extra []any, recursive bool) error {
		fn, ok := rt.Callable(cb)
		if !ok {
			return &valueError{message: "array_walk(): Argument #2 ($callback) must be a valid callback"}
		}
		script := rt.PhpxCallbackIsScript(cb)
		visit := func(target *model.Array, key, val any) error {
			if recursive && modelutil.IsCollection(val) {
				return walk(val, cb, extra, true)
			}
			var cell *model.Cell
			first := val
			if script {
				first = &model.RefArg{Value: val, Make: func() *model.Cell {
					cell = &model.Cell{V: val}
					return cell
				}}
			}
			args := append([]any{first, key}, extra...)
			if _, err := fn(args...); err != nil {
				return err
			}
			if cell != nil && target != nil {
				target.Set(key, cell.V)
			}
			return nil
		}
		target, ok := arr.(*model.Array)
		if !ok {
			for _, e := range entriesOf(arr) {
				if err := visit(nil, e.key, e.val); err != nil {
					return err
				}
			}
			return nil
		}
		// The callback writes into the elements, so an array shared with a
		// copy splits first: the elements it walks are this array's own
		// handles and a write does not reach the copy.
		target.Split()
		pos := 0
		for {
			keys := target.Keys()
			if pos >= len(keys) {
				return nil
			}
			key := keys[pos]
			val, exists := target.Get(key)
			if !exists {
				pos++
				continue
			}
			if err := visit(target, key, val); err != nil {
				return err
			}
			next := target.Keys()
			idx := -1
			for i, k := range next {
				if k == key {
					idx = i
					break
				}
			}
			if idx >= 0 {
				pos = idx + 1
			} else if pos > len(next) {
				// The current key was removed by the callback: its successor
				// shifted into pos, so the position stays put.
				pos = len(next)
			}
		}
	}
	rt.RegisterFunc("array_walk", func(arr, cb any, extra ...any) (bool, error) {
		return true, walk(arr, cb, extra, false)
	})
	rt.RegisterFunc("array_walk_recursive", func(arr, cb any, extra ...any) (bool, error) {
		return true, walk(arr, cb, extra, true)
	})
}

// registerNatSort installs natsort and natcasesort, which order an array by
// natural comparison and keep the keys.
func registerNatSort(rt *runner.Runtime) {
	natural := func(fold bool) func(arr any) bool {
		return func(arr any) bool {
			target, ok := arr.(*model.Array)
			if !ok {
				return false
			}
			cmp, found := rt.Callable("strnatcmp")
			if !found {
				return false
			}
			items := entriesOf(target)
			sort.SliceStable(items, func(i, j int) bool {
				a, b := phpval.String(items[i].val), phpval.String(items[j].val)
				if fold {
					a, b = strings.ToLower(a), strings.ToLower(b)
				}
				r, _ := cmp(a, b)
				return phpval.Int(r) < 0
			})
			target.Clear()
			for _, e := range items {
				target.Set(e.key, e.val)
			}
			return true
		}
	}
	rt.RegisterFunc("natsort", natural(false))
	rt.RegisterFunc("natcasesort", natural(true))
}
