package stdlib

import (
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib/ps"
)

// RegisterFS reroots the filesystem bindings Register installed at dir, which
// a path from PHP resolves under and cannot climb out of.
func RegisterFS(rt *runner.Runtime, dir string) {
	for _, fs := range fsRoots {
		if fs.exec && rt.Profile()&Exec == 0 {
			continue
		}
		if selected(rt, fs.area) {
			fs.register(rt, dir)
		}
	}
	if selected(rt, runner.NamespaceLate) {
		runner.PhpxRunLate(rt)
	}
}

// fsRoots pairs each rerooted area with its register function, exec areas with Exec.
var fsRoots = []struct {
	area     string
	exec     bool
	register func(*runner.Runtime, string)
}{
	{`Runtime\PS\Files`, false, ps.RegisterFilesRoot},
	{`Runtime\PS\GD`, false, ps.RegisterGDRoot},
	{`Runtime\PS\Auth`, false, ps.RegisterAuthRoot},
	{`Runtime\PS\Session`, false, ps.RegisterSessionRoot},
	{`Runtime\PS\Exec`, true, ps.RegisterPExecRoot},
}

// selected reports whether the runtime's areas include the named one: a runtime
// built with no selection carries every area, and one built with a selection
// reroots only the bindings of the areas it installed.
func selected(rt *runner.Runtime, area string) bool {
	return len(runner.SelectAreas([]runner.Area{{Name: area}}, rt.Areas())) == 1
}
