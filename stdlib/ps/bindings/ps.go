// Package bindings mounts the Runtime\PS areas on a build.
package bindings

import (
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib/ps"
)

func init() {
	for _, area := range ps.Areas {
		runner.RegisterProfileArea(area.Name, area.Profile, area.Installer)
		runner.RegisterNamespace(area.Name, area.Installer)
	}
}
